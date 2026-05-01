# Namecheap Domain Exporter

Prometheus exporter for Namecheap domain expiration dates.

The exporter polls the Namecheap `namecheap.domains.getList` API, converts each domain expiration date to a Unix timestamp, and serves the result as Prometheus metrics.

## Metrics

```text
namecheap_domain_expiration_timestamp_seconds{domain="example.com"} 1798675200
```

The metric value is the domain expiration date as Unix seconds. The `domain` label contains the domain name returned by Namecheap.

The exporter also exposes a health endpoint:

```text
GET /healthz
```

## Requirements

- Go 1.26.2 or newer
- A Namecheap account with API access enabled
- A Namecheap API key
- The public client IP address allowed to call the Namecheap API

## Namecheap API Access

This exporter calls the Namecheap `namecheap.domains.getList` API. Namecheap API access is account-level, disabled by default, and restricted to whitelisted client IP addresses.

Useful Namecheap documentation:

- [Namecheap API introduction](https://www.namecheap.com/support/api/intro/): account requirements, authentication parameters, API endpoints, and sandbox notes.
- [`namecheap.domains.getList` API method](https://www.namecheap.com/support/api/methods/domains/get-list/): the specific API command used by this exporter.
- [Namecheap API Access page](https://ap.www.namecheap.com/settings/tools/apiaccess/): login-required page for enabling API access, generating an API key, and managing whitelisted IP addresses.

Production setup:

1. Sign in to Namecheap and open the API Access page.
2. Enable API access for the account. If the page is unavailable or API access cannot be enabled, check Namecheap's API requirements in the API introduction above.
3. Generate or copy the API key.
4. Add the public egress IP address of the machine running the exporter to the allowed IP list.
5. Configure the exporter with that same IP address as `namecheap.client_ip` or `NDT_NAMECHEAP_CLIENT_IP`.

Use the production endpoint for real account data:

```text
https://api.namecheap.com/xml.response
```

## Namecheap Sandbox

Use Namecheap's sandbox before pointing the exporter at a real account. The sandbox is separate from production: it uses a separate account, separate API key, separate whitelisted IP list, and separate test domains.

Sandbox setup:

1. Create or sign in to a sandbox account at [sandbox.namecheap.com](https://sandbox.namecheap.com/).
2. Enable API access and generate an API key in the sandbox account.
3. Add the public egress IP address of the machine running the exporter to the sandbox allowed IP list.
4. Create or register sandbox test domains if you want non-empty domain metrics.
5. Run the exporter with the sandbox endpoint:

```bash
NDT_NAMECHEAP_API_USER=your-sandbox-api-user \
NDT_NAMECHEAP_API_KEY=your-sandbox-api-key \
NDT_NAMECHEAP_USERNAME=your-sandbox-username \
NDT_NAMECHEAP_CLIENT_IP=your-public-client-ip \
NDT_NAMECHEAP_ENDPOINT=https://api.sandbox.namecheap.com/xml.response \
go run .
```

Then verify the exporter can reach the sandbox API:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/metrics
```

If the sandbox account has no domains, the exporter can still be healthy while exposing no `namecheap_domain_expiration_timestamp_seconds` samples.

## Configuration

Configuration can be provided with a YAML file or environment variables.

By default, the exporter looks for `config.yaml` next to the executable. Set `NDT_CONFIG` to point at a different file.

```bash
cp config.example.yaml config.yaml
```

Example configuration:

```yaml
namecheap:
  api_user: "your-api-user"
  api_key: "your-api-key"
  username: "your-namecheap-username"
  client_ip: "your-public-client-ip"
  endpoint: "https://api.namecheap.com/xml.response"
  page_size: 100
  timeout: "10s"

server:
  address: ":8080"
  metrics_path: "/metrics"

refresh_interval: "1h"
```

Required settings:

| YAML key | Environment variable | Description |
| --- | --- | --- |
| `namecheap.api_user` | `NDT_NAMECHEAP_API_USER` | Namecheap API user. |
| `namecheap.api_key` | `NDT_NAMECHEAP_API_KEY` | Namecheap API key. |
| `namecheap.username` | `NDT_NAMECHEAP_USERNAME` | Namecheap username to query. |
| `namecheap.client_ip` | `NDT_NAMECHEAP_CLIENT_IP` | Public client IP allowed by Namecheap. |

Optional settings:

| YAML key | Environment variable | Default | Description |
| --- | --- | --- | --- |
| `namecheap.endpoint` | `NDT_NAMECHEAP_ENDPOINT` | `https://api.namecheap.com/xml.response` | Namecheap API endpoint. Use `https://api.sandbox.namecheap.com/xml.response` for sandbox. |
| `namecheap.page_size` | `NDT_NAMECHEAP_PAGE_SIZE` | `100` | Page size for Namecheap domain list requests. Must be between `1` and `100`. |
| `namecheap.timeout` | `NDT_NAMECHEAP_TIMEOUT` | `10s` | HTTP timeout for Namecheap API requests. |
| `server.address` | `NDT_SERVER_ADDRESS` | `:8080` | HTTP listen address. |
| `server.metrics_path` | `NDT_SERVER_METRICS_PATH` | `/metrics` | Prometheus metrics path. Must start with `/`. |
| `refresh_interval` | `NDT_REFRESH_INTERVAL` | `1h` | How often the exporter refreshes domains from Namecheap. |

Environment variables override values from the YAML file.

## Running Locally

```bash
go run .
```

Use an explicit config file:

```bash
NDT_CONFIG=/path/to/config.yaml go run .
```

Use environment variables only:

```bash
NDT_NAMECHEAP_API_USER=your-api-user \
NDT_NAMECHEAP_API_KEY=your-api-key \
NDT_NAMECHEAP_USERNAME=your-namecheap-username \
NDT_NAMECHEAP_CLIENT_IP=your-public-client-ip \
go run .
```

Check the exporter:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/metrics
```

## Docker

Build the image:

```bash
docker build -t namecheap-domain-exporter .
```

Run with a config file:

```bash
docker run --rm \
  -p 8080:8080 \
  -v "$(pwd)/config.yaml:/app/config.yaml:ro" \
  namecheap-domain-exporter
```

Run with environment variables:

```bash
docker run --rm \
  -p 8080:8080 \
  -e NDT_NAMECHEAP_API_USER=your-api-user \
  -e NDT_NAMECHEAP_API_KEY=your-api-key \
  -e NDT_NAMECHEAP_USERNAME=your-namecheap-username \
  -e NDT_NAMECHEAP_CLIENT_IP=your-public-client-ip \
  namecheap-domain-exporter
```

## Prometheus

Example scrape config:

```yaml
scrape_configs:
  - job_name: namecheap-domain-exporter
    static_configs:
      - targets:
          - localhost:8080
```

Example alert for domains expiring in the next 30 days:

```yaml
groups:
  - name: namecheap-domains
    rules:
      - alert: NamecheapDomainExpiringSoon
        expr: namecheap_domain_expiration_timestamp_seconds - time() < 30 * 24 * 60 * 60
        for: 1h
        labels:
          severity: warning
        annotations:
          summary: "Domain {{ $labels.domain }} expires soon"
```

## Development

Run automated tests:

```bash
go test ./...
```

The automated tests use local HTTP test servers and do not call Namecheap. To test against Namecheap's sandbox API, use the sandbox run command above and inspect `/healthz` and `/metrics`.

Build a local binary:

```bash
go build -o namecheap-domain-exporter .
```

## Notes

- Failed refreshes are logged and the previous metric values remain served.
- Domains that disappear from the Namecheap response are removed from the metric set on the next successful refresh.
- Secrets should be provided through environment variables or an untracked `config.yaml`. The repository ignores `config.yaml` and `config.yml`.
