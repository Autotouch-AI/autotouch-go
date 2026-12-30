# Autotouch Go SDK & CLI

[![Go Reference](https://pkg.go.dev/badge/github.com/Autotouch-AI/autotouch-go.svg)](https://pkg.go.dev/github.com/Autotouch-AI/autotouch-go)
[![CI](https://github.com/Autotouch-AI/autotouch-go/actions/workflows/ci.yml/badge.svg)](https://github.com/Autotouch-AI/autotouch-go/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Official Go SDK and standalone CLI binary for [Autotouch AI](https://www.autotouch.ai).

Autotouch is the AI-first sales engagement platform that brings all the right outbound context into one place for growing sales teams. Account research, buying signals, verified emails and mobiles, multichannel sequences, a parallel dialer, and CRM history live together so AI agents and reps work from the full picture, whether you automate outreach or have reps review and approve drafts.

- **Zero external runtime dependencies** — built entirely on the Go standard library (`net/http`, `encoding/json`, `context`).
- **Typed requests, responses, and errors** — inspect API failures cleanly with `errors.As` and `*autotouch.APIError`.
- **Standalone CLI** — prebuilt single-file binaries for Windows (`x64`, `arm64`), Linux (`amd64`), and macOS (`arm64`).
- **Context-aware & concurrent-safe** — reuse a single `*autotouch.Client` across goroutines.
- **Go 1.21+** supported.

## Installation

### Go SDK

```bash
go get github.com/Autotouch-AI/autotouch-go
```

### CLI

Install via Go:

```bash
go install github.com/Autotouch-AI/autotouch-go/cmd/autotouch@latest
```

Install on Windows via Scoop:

```powershell
scoop bucket add autotouch https://github.com/Autotouch-AI/scoop-bucket
scoop install autotouch
```

Install on Windows via Winget (once published):

```powershell
winget install AutotouchAI.Autotouch
```

Or download a prebuilt archive directly from [GitHub Releases](https://github.com/Autotouch-AI/autotouch-go/releases).

## CLI Quickstart

```bash
export AUTOTOUCH_API_KEY="your-api-key"

autotouch --version
autotouch auth check
autotouch leads query --search "acme.com" --limit 25
autotouch leads get <lead_id>
autotouch companies query --search "acme" --limit 25
autotouch companies get <company_id>
```

## Authentication

Generate a scoped Developer API Key in [Autotouch](https://app.autotouch.ai) (**Settings → Developer API Keys**). See the [REST API Quickstart](https://www.autotouch.ai/docs/api/quickstart) for required scopes such as `leads:read`, `leads:write`, `companies:read`, and `companies:write`.

Export `AUTOTOUCH_API_KEY` in your environment and call `autotouch.NewClientFromEnv()`, or pass your key directly to `autotouch.NewClient()`:

```bash
export AUTOTOUCH_API_KEY="your-api-key"
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	autotouch "github.com/Autotouch-AI/autotouch-go"
)

func main() {
	client, err := autotouch.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	auth, err := client.Auth.Check(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Authenticated as %s (scopes: %v)\n", auth.Email, auth.GrantedScopes)
}
```

You can customize the base URL, timeout, HTTP client, or `User-Agent` with functional options:

```go
client, err := autotouch.NewClient(
	"your-api-key",
	autotouch.WithBaseURL("https://app.autotouch.ai/api"),
	autotouch.WithTimeout(30*time.Second),
)
```

## Go SDK Quickstart

### Leads

```go
ctx := context.Background()

// Create a lead
lead, err := client.Leads.Create(ctx, &autotouch.CreateLeadRequest{
	Email:         "alex@acme.com",
	FirstName:     "Alex",
	LastName:      "Rivera",
	Title:         "VP of Sales",
	CompanyName:   "Acme Corp",
	CompanyDomain: "acme.com",
	LeadStatus:    "qualified",
})
if err != nil {
	log.Fatal(err)
}

// Fetch a lead by ID
fetched, err := client.Leads.Get(ctx, lead.ID)

// Update scalar profile fields (PUT /leads/{id})
updated, err := client.Leads.Update(ctx, lead.ID, &autotouch.UpdateLeadRequest{
	Title: "SVP of Sales",
})

// Add email or phone contact channels (POST /leads/{id}/contact-channels)
_, err = client.Leads.AddContactChannels(ctx, lead.ID, &autotouch.ContactChannelsRequest{
	Emails: []string{"alex.rivera@acme.com"},
	Phones: []string{"+14155550199"},
})

// Query leads (emails are returned in EmailAddresses; PrimaryEmail() returns the primary address)
page, err := client.Leads.Query(ctx, &autotouch.QueryLeadsRequest{
	Search: "acme.com",
	Limit:  25,
})
for _, item := range page.Leads {
	fmt.Println(item.ID, item.PrimaryEmail())
}

// Upsert a lead by email (updates scalar fields if matched, creates otherwise)
upserted, err := client.Leads.UpsertByEmail(ctx, "alex@acme.com", &autotouch.CreateLeadRequest{
	Title:       "CRO",
	CompanyName: "Acme Corp",
})

// Delete one or more leads
_, err = client.Leads.Delete(ctx, lead.ID)
```

### Companies

```go
ctx := context.Background()

// Create a company (employee_count is sent as a string)
company, err := client.Companies.Create(ctx, &autotouch.CreateCompanyRequest{
	Name:          "Acme Corp",
	Domain:        "acme.com",
	Industry:      "Software",
	EmployeeCount: "120",
	City:          "New York",
	Country:       "United States",
})
if err != nil {
	log.Fatal(err)
}

// Fetch a company by ID
fetched, err := client.Companies.Get(ctx, company.ID)

// Update mutable company fields (PATCH /companies/{id}; domain is immutable)
updated, err := client.Companies.Update(ctx, company.ID, &autotouch.UpdateCompanyRequest{
	Industry: "B2B SaaS",
})

// Query companies
page, err := client.Companies.Query(ctx, &autotouch.QueryCompaniesRequest{
	Search:        "acme.com",
	QualifiedOnly: false,
	Limit:         25,
})
for _, item := range page.Companies {
	fmt.Println(item.ID, item.Name, item.Domain)
}

// Delete one or more companies
_, err = client.Companies.Delete(ctx, company.ID)
```

### Error Handling

Non-2xx responses return a typed `*autotouch.APIError`:

```go
_, err := client.Auth.Check(ctx)
if err != nil {
	var apiErr *autotouch.APIError
	if errors.As(err, &apiErr) {
		switch {
		case apiErr.IsAuthError():
			log.Fatalf("authentication failed (%d): %s", apiErr.StatusCode, apiErr.Message)
		case apiErr.IsNotFound():
			log.Fatalf("resource not found: %s", apiErr.Message)
		case apiErr.IsRateLimited():
			log.Fatalf("rate limited: %s", apiErr.Message)
		default:
			log.Fatalf("API error (%d): %s", apiErr.StatusCode, apiErr.Message)
		}
	}
	log.Fatalf("request error: %v", err)
}
```

## API Reference

| Method | HTTP Endpoint | Description |
| --- | --- | --- |
| `client.Auth.Check(ctx)` | `GET /auth/check` | Verify credentials and inspect granted scopes |
| `client.Leads.Create(ctx, req)` | `POST /leads/` | Create a lead |
| `client.Leads.Get(ctx, id)` | `GET /leads/{id}` | Retrieve a lead by ID |
| `client.Leads.Update(ctx, id, req)` | `PUT /leads/{id}` | Update a lead's scalar profile fields |
| `client.Leads.AddContactChannels(ctx, id, req)` | `POST /leads/{id}/contact-channels` | Merge email or phone contact channels onto a lead |
| `client.Leads.Query(ctx, req)` | `POST /leads/query` | Search, filter, and paginate leads |
| `client.Leads.UpsertByEmail(ctx, email, req)` | `POST /leads/query` + `PUT`/`POST` | Update matching lead by email or create a new lead |
| `client.Leads.Delete(ctx, ids...)` | `POST /leads/delete` | Delete one or more leads by ID |
| `client.Companies.Create(ctx, req)` | `POST /companies/` | Create a company |
| `client.Companies.Get(ctx, id)` | `GET /companies/{id}` | Retrieve a company by ID |
| `client.Companies.Update(ctx, id, req)` | `PATCH /companies/{id}` | Update mutable company fields |
| `client.Companies.Query(ctx, req)` | `POST /companies/query` | Search, filter, and paginate companies |
| `client.Companies.Delete(ctx, ids...)` | `POST /companies/delete` | Delete one or more companies by ID |

## Related Resources

- [Autotouch AI](https://www.autotouch.ai)
- [REST API Quickstart](https://www.autotouch.ai/docs/api/quickstart)
- [Integrations](https://www.autotouch.ai/integrations)
- [Autotouch App](https://app.autotouch.ai)
- [Go Package Documentation (pkg.go.dev)](https://pkg.go.dev/github.com/Autotouch-AI/autotouch-go)

## License

MIT — see [LICENSE](LICENSE).

## Configuration (`autotouch.json`)

Projects using the Autotouch CLI, SDKs, or webhook integrations can validate `autotouch.json` / `.autotouch.json` configuration files using the published JSON Schema (`schema/autotouch.schema.json`):

```json
{
  "$schema": "https://raw.githubusercontent.com/Autotouch-AI/autotouch-go/main/schema/autotouch.schema.json",
  "baseUrl": "https://app.autotouch.ai/api",
  "apiKeyEnv": "AUTOTOUCH_API_KEY",
  "timeoutSeconds": 30,
  "defaults": {
    "limit": 25,
    "includeResearchData": false
  }
}
```
