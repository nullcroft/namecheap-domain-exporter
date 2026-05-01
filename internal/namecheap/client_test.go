package namecheap

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRequestURLUsesConfiguredParameters(t *testing.T) {
	client := NewClientWithHTTPClient(Config{
		APIUser:  "api-user",
		APIKey:   "api-key",
		Username: "username",
		ClientIP: "198.51.100.7",
		Endpoint: "https://api.example.test/xml.response?existing=true",
		PageSize: 50,
	}, nil)

	requestURL, err := client.requestURL(3)
	if err != nil {
		t.Fatalf("requestURL() error = %v", err)
	}

	parsed, err := url.Parse(requestURL)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}

	query := parsed.Query()
	want := map[string]string{
		"ApiUser":  "api-user",
		"ApiKey":   "api-key",
		"UserName": "username",
		"ClientIp": "198.51.100.7",
		"Command":  "namecheap.domains.getList",
		"Page":     "3",
		"PageSize": "50",
		"existing": "true",
	}

	for key, value := range want {
		if query.Get(key) != value {
			t.Fatalf("query %s = %q, want %q", key, query.Get(key), value)
		}
	}
}

func TestDomainsFetchesPagesAndParsesMinimalXML(t *testing.T) {
	var requestedPages []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := r.URL.Query().Get("Page")
		requestedPages = append(requestedPages, page)

		switch page {
		case "1":
			_, _ = fmt.Fprint(w, domainListXML(2, 1, 1, `
<Domain Name="example.com" Expires="12/31/2026" />
`))
		case "2":
			_, _ = fmt.Fprint(w, domainListXML(2, 2, 1, `
<Domain Name="example.net" Expires="2027-01-01T00:00:00Z" />
`))
		default:
			http.Error(w, "unexpected page", http.StatusBadRequest)
		}
	}))
	defer server.Close()

	client := testClient(server.URL, server.Client(), 1)

	domains, err := client.Domains(context.Background())
	if err != nil {
		t.Fatalf("Domains() error = %v", err)
	}

	if !reflect.DeepEqual(requestedPages, []string{"1", "2"}) {
		t.Fatalf("requestedPages = %#v, want [1 2]", requestedPages)
	}
	if len(domains) != 2 {
		t.Fatalf("len(domains) = %d, want 2", len(domains))
	}
	if domains[0].Name != "example.com" {
		t.Fatalf("domains[0].Name = %q, want example.com", domains[0].Name)
	}
	if got := domains[0].Expires.Format("2006-01-02"); got != "2026-12-31" {
		t.Fatalf("domains[0].Expires = %q, want 2026-12-31", got)
	}
	if domains[1].Name != "example.net" {
		t.Fatalf("domains[1].Name = %q, want example.net", domains[1].Name)
	}
}

func TestDomainPageReturnsNamecheapAPIErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, `
<ApiResponse Status="ERROR">
  <Errors>
    <Error Number="101">Bad credentials</Error>
  </Errors>
</ApiResponse>
`)
	}))
	defer server.Close()

	client := testClient(server.URL, server.Client(), 100)

	_, err := client.domainPage(context.Background(), 1)
	if err == nil {
		t.Fatal("domainPage() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "101: Bad credentials") {
		t.Fatalf("domainPage() error = %q, want Namecheap error details", err.Error())
	}
}

func testClient(endpoint string, httpClient *http.Client, pageSize int) *Client {
	return NewClientWithHTTPClient(Config{
		APIUser:  "api-user",
		APIKey:   "api-key",
		Username: "username",
		ClientIP: "198.51.100.7",
		Endpoint: endpoint,
		PageSize: pageSize,
		Timeout:  time.Second,
	}, httpClient)
}

func domainListXML(totalItems int, currentPage int, pageSize int, domains string) string {
	return fmt.Sprintf(`
<ApiResponse Status="OK">
  <CommandResponse Type="namecheap.domains.getList">
    <DomainGetListResult>
      %s
    </DomainGetListResult>
    <Paging>
      <TotalItems>%d</TotalItems>
      <CurrentPage>%d</CurrentPage>
      <PageSize>%d</PageSize>
    </Paging>
  </CommandResponse>
</ApiResponse>
`, domains, totalItems, currentPage, pageSize)
}
