package namecheap

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	DefaultEndpoint = "https://api.namecheap.com/xml.response"
	DefaultPageSize = 100
)

type Config struct {
	APIUser  string
	APIKey   string
	Username string
	ClientIP string
	Endpoint string
	PageSize int
	Timeout  time.Duration
}

type Domain struct {
	Name    string
	Expires time.Time
}

type Client struct {
	config     Config
	httpClient *http.Client
}

func NewClient(cfg Config) *Client {
	return NewClientWithHTTPClient(cfg, &http.Client{Timeout: cfg.Timeout})
}

func NewClientWithHTTPClient(cfg Config, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: cfg.Timeout}
	}
	return &Client{config: cfg, httpClient: httpClient}
}

func (c Config) Validate() error {
	missing := []string{}
	if c.APIUser == "" {
		missing = append(missing, "namecheap.api_user")
	}
	if c.APIKey == "" {
		missing = append(missing, "namecheap.api_key")
	}
	if c.Username == "" {
		missing = append(missing, "namecheap.username")
	}
	if c.ClientIP == "" {
		missing = append(missing, "namecheap.client_ip")
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing required config: %s", strings.Join(missing, ", "))
	}

	if c.Endpoint == "" {
		return errors.New("namecheap.endpoint must not be empty")
	}
	if _, err := url.ParseRequestURI(c.Endpoint); err != nil {
		return fmt.Errorf("namecheap.endpoint is invalid: %w", err)
	}
	if c.PageSize <= 0 || c.PageSize > DefaultPageSize {
		return fmt.Errorf("namecheap.page_size must be between 1 and %d", DefaultPageSize)
	}
	if c.Timeout <= 0 {
		return errors.New("namecheap.timeout must be greater than zero")
	}

	return nil
}

func (c *Client) Domains(ctx context.Context) ([]Domain, error) {
	domains := []Domain{}
	page := 1

	for {
		response, err := c.domainPage(ctx, page)
		if err != nil {
			return nil, err
		}

		for _, d := range response.CommandResponse.Domains {
			domains = append(domains, Domain{Name: d.Name, Expires: d.Expires.Time})
		}

		paging := response.CommandResponse.Paging
		if paging.TotalItems == 0 || len(domains) >= paging.TotalItems {
			break
		}
		if paging.CurrentPage <= 0 || paging.PageSize <= 0 || len(response.CommandResponse.Domains) == 0 {
			break
		}

		page++
	}

	return domains, nil
}

func (c *Client) domainPage(ctx context.Context, page int) (apiResponse, error) {
	requestURL, err := c.requestURL(page)
	if err != nil {
		return apiResponse{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return apiResponse{}, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return apiResponse{}, fmt.Errorf("request Namecheap domains page %d: %w", page, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return apiResponse{}, fmt.Errorf("read Namecheap response: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return apiResponse{}, fmt.Errorf("namecheap returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var response apiResponse
	if err := xml.Unmarshal(body, &response); err != nil {
		return apiResponse{}, fmt.Errorf("parse Namecheap XML: %w", err)
	}
	if !strings.EqualFold(response.Status, "OK") {
		return apiResponse{}, fmt.Errorf("namecheap API error: %s", formatAPIErrors(response.Errors))
	}

	return response, nil
}

func (c *Client) requestURL(page int) (string, error) {
	endpoint, err := url.Parse(c.config.Endpoint)
	if err != nil {
		return "", fmt.Errorf("parse Namecheap endpoint: %w", err)
	}

	query := endpoint.Query()
	query.Set("ApiUser", c.config.APIUser)
	query.Set("ApiKey", c.config.APIKey)
	query.Set("UserName", c.config.Username)
	query.Set("ClientIp", c.config.ClientIP)
	query.Set("Command", "namecheap.domains.getList")
	query.Set("Page", fmt.Sprintf("%d", page))
	query.Set("PageSize", fmt.Sprintf("%d", c.config.PageSize))
	endpoint.RawQuery = query.Encode()

	return endpoint.String(), nil
}

func formatAPIErrors(apiErrors []apiError) string {
	if len(apiErrors) == 0 {
		return "unknown error"
	}

	messages := make([]string, 0, len(apiErrors))
	for _, apiErr := range apiErrors {
		message := strings.TrimSpace(apiErr.Message)
		if apiErr.Number != "" {
			message = fmt.Sprintf("%s: %s", apiErr.Number, message)
		}
		messages = append(messages, message)
	}

	return strings.Join(messages, "; ")
}

type namecheapDate struct {
	time.Time
}

func (d *namecheapDate) UnmarshalXMLAttr(attr xml.Attr) error {
	layouts := []string{
		"01/02/2006",
		"01/02/2006 15:04:05",
		time.RFC3339,
	}

	for _, layout := range layouts {
		parsed, err := time.Parse(layout, attr.Value)
		if err == nil {
			d.Time = parsed
			return nil
		}
	}

	return fmt.Errorf("unknown Namecheap date format %q", attr.Value)
}

type apiResponse struct {
	Status          string          `xml:"Status,attr"`
	Errors          []apiError      `xml:"Errors>Error"`
	CommandResponse commandResponse `xml:"CommandResponse"`
}

type apiError struct {
	Number  string `xml:"Number,attr"`
	Message string `xml:",chardata"`
}

type commandResponse struct {
	Domains []domainXML `xml:"DomainGetListResult>Domain"`
	Paging  paging      `xml:"Paging"`
}

type domainXML struct {
	Name    string        `xml:"Name,attr"`
	Expires namecheapDate `xml:"Expires,attr"`
}

type paging struct {
	TotalItems  int `xml:"TotalItems"`
	CurrentPage int `xml:"CurrentPage"`
	PageSize    int `xml:"PageSize"`
}
