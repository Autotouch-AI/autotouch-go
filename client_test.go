package autotouch_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	autotouch "github.com/Autotouch-AI/autotouch-go"
)

func newTestServerClient(t *testing.T, handler http.HandlerFunc) (*autotouch.Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	client, err := autotouch.NewClient(
		"at_test_key_123",
		autotouch.WithBaseURL(srv.URL),
		autotouch.WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	return client, srv
}

func decodeJSONBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		t.Fatalf("decode request body: %v", err)
	}
	return body
}

func TestNewClientValidation(t *testing.T) {
	if _, err := autotouch.NewClient(""); !errors.Is(err, autotouch.ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey, got %v", err)
	}
	if _, err := autotouch.NewClient("   "); !errors.Is(err, autotouch.ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey for whitespace, got %v", err)
	}
	if _, err := autotouch.NewClient("key", autotouch.WithBaseURL("not-a-url")); err == nil {
		t.Fatal("expected error for invalid base URL")
	}
	if _, err := autotouch.NewClient("key", autotouch.WithTimeout(0)); err == nil {
		t.Fatal("expected error for zero timeout")
	}
	if _, err := autotouch.NewClient("key", autotouch.WithHTTPClient(nil)); err == nil {
		t.Fatal("expected error for nil HTTP client")
	}
	if _, err := autotouch.NewClient("key", autotouch.WithUserAgent("  ")); err == nil {
		t.Fatal("expected error for empty user agent")
	}

	c, err := autotouch.NewClient(
		"secret_should_not_appear",
		autotouch.WithBaseURL("https://app.autotouch.ai/api/"),
		autotouch.WithTimeout(15*time.Second),
		autotouch.WithUserAgent("my-app/1.0"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.BaseURL() != "https://app.autotouch.ai/api" {
		t.Fatalf("unexpected base URL: %q", c.BaseURL())
	}
	if c.UserAgent() != "my-app/1.0" {
		t.Fatalf("unexpected user agent: %q", c.UserAgent())
	}
	if strings.Contains(c.String(), "secret_should_not_appear") {
		t.Fatal("String() must not expose API key")
	}
}

func TestNewClientFromEnv(t *testing.T) {
	t.Setenv(autotouch.EnvAPIKey, "")
	t.Setenv(autotouch.EnvBaseURL, "")
	if _, err := autotouch.NewClientFromEnv(); !errors.Is(err, autotouch.ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey, got %v", err)
	}

	t.Setenv(autotouch.EnvAPIKey, "at_env_key")
	t.Setenv(autotouch.EnvBaseURL, "https://example.autotouch.ai/api/")
	c, err := autotouch.NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv failed: %v", err)
	}
	if c.BaseURL() != "https://example.autotouch.ai/api" {
		t.Fatalf("expected env base URL, got %q", c.BaseURL())
	}
}

func TestAuthCheck(t *testing.T) {
	client, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/auth/check" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer at_test_key_123" {
			t.Errorf("unexpected Authorization header: %q", got)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("unexpected Accept header: %q", got)
		}
		if got := r.Header.Get("User-Agent"); got != "autotouch-go/"+autotouch.Version {
			t.Errorf("unexpected User-Agent: %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"ok": true,
			"auth_type": "api_key",
			"user_id": "usr_1",
			"email": "rep@acme.com",
			"organization_id": "org_1",
			"api_key_id": "key_1",
			"api_key_name": "CI Key",
			"granted_scopes": ["leads:read", "leads:write", "companies:read", "companies:write"]
		}`))
	})

	resp, err := client.Auth.Check(context.Background())
	if err != nil {
		t.Fatalf("Auth.Check failed: %v", err)
	}
	if !resp.OK || resp.Email != "rep@acme.com" || len(resp.GrantedScopes) != 4 {
		t.Fatalf("unexpected AuthCheckResponse: %+v", resp)
	}
}

func TestLeadsCRUDAndContactChannels(t *testing.T) {
	var mu sync.Mutex
	var calls []string

	client, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls = append(calls, r.Method+" "+r.URL.Path)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")

		switch r.Method + " " + r.URL.Path {
		case "POST /leads/":
			body := decodeJSONBody(t, r)
			if body["email"] != "alex@acme.com" || body["company_domain"] != "acme.com" {
				t.Errorf("unexpected create lead payload: %+v", body)
			}
			_, _ = w.Write([]byte(`{
				"id": "lead_123",
				"first_name": "Alex",
				"last_name": "Rivera",
				"title": "VP of Sales",
				"company_name": "Acme Corp",
				"company_domain": "acme.com",
				"email_addresses": [{"address": "alex@acme.com", "is_primary": true}]
			}`))
		case "GET /leads/lead_123":
			_, _ = w.Write([]byte(`{
				"id": "lead_123",
				"first_name": "Alex",
				"last_name": "Rivera",
				"email_addresses": [{"address": "alex@acme.com", "is_primary": true}]
			}`))
		case "PUT /leads/lead_123":
			body := decodeJSONBody(t, r)
			if body["title"] != "SVP of Sales" {
				t.Errorf("unexpected update lead payload: %+v", body)
			}
			if _, hasEmail := body["email"]; hasEmail {
				t.Errorf("update payload must not include email")
			}
			_, _ = w.Write([]byte(`{
				"id": "lead_123",
				"first_name": "Alex",
				"title": "SVP of Sales",
				"email_addresses": [{"address": "alex@acme.com", "is_primary": true}]
			}`))
		case "POST /leads/lead_123/contact-channels":
			body := decodeJSONBody(t, r)
			emails, _ := body["emails"].([]any)
			phones, _ := body["phones"].([]any)
			if len(emails) != 1 || emails[0] != "alex.alt@acme.com" {
				t.Errorf("unexpected emails payload: %+v", body)
			}
			if len(phones) != 1 || phones[0] != "+14155550199" {
				t.Errorf("unexpected phones payload: %+v", body)
			}
			_, _ = w.Write([]byte(`{
				"lead": {
					"id": "lead_123",
					"email_addresses": [
						{"address": "alex@acme.com", "is_primary": true},
						{"address": "alex.alt@acme.com"}
					],
					"phone_numbers": [{"number": "+14155550199"}]
				}
			}`))
		case "POST /leads/query":
			body := decodeJSONBody(t, r)
			pag, _ := body["pagination"].(map[string]any)
			if pag["limit"] != float64(10) || body["search"] != "acme.com" {
				t.Errorf("unexpected query payload: %+v", body)
			}
			_, _ = w.Write([]byte(`{
				"leads": [{
					"id": "lead_123",
					"first_name": "Alex",
					"email_addresses": [{"address": "alex@acme.com", "is_primary": true}]
				}],
				"has_more": false,
				"total_count": 1
			}`))
		case "POST /leads/delete":
			body := decodeJSONBody(t, r)
			sel, _ := body["selection"].(map[string]any)
			ids, _ := sel["ids"].([]any)
			if sel["mode"] != "ids" || len(ids) != 1 || ids[0] != "lead_123" {
				t.Errorf("unexpected delete payload: %+v", body)
			}
			_, _ = w.Write([]byte(`{"success": true, "status": "queued", "deleted_count": 1}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	ctx := context.Background()

	created, err := client.Leads.Create(ctx, &autotouch.CreateLeadRequest{
		Email:         "alex@acme.com",
		FirstName:     "Alex",
		LastName:      "Rivera",
		Title:         "VP of Sales",
		CompanyName:   "Acme Corp",
		CompanyDomain: "acme.com",
	})
	if err != nil {
		t.Fatalf("Leads.Create failed: %v", err)
	}
	if created.ID != "lead_123" || created.PrimaryEmail() != "alex@acme.com" {
		t.Fatalf("unexpected created lead: %+v", created)
	}

	fetched, err := client.Leads.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Leads.Get failed: %v", err)
	}
	if fetched.ID != "lead_123" {
		t.Fatalf("unexpected fetched lead: %+v", fetched)
	}

	updated, err := client.Leads.Update(ctx, created.ID, &autotouch.UpdateLeadRequest{
		Title: "SVP of Sales",
	})
	if err != nil {
		t.Fatalf("Leads.Update failed: %v", err)
	}
	if updated.Title != "SVP of Sales" {
		t.Fatalf("unexpected updated title: %q", updated.Title)
	}

	chResp, err := client.Leads.AddContactChannels(ctx, created.ID, &autotouch.ContactChannelsRequest{
		Emails: []string{"alex.alt@acme.com"},
		Phones: []string{"+14155550199"},
	})
	if err != nil {
		t.Fatalf("Leads.AddContactChannels failed: %v", err)
	}
	if chResp.Lead == nil || !chResp.Lead.MatchesEmail("ALEX.ALT@ACME.COM") {
		t.Fatalf("expected merged email on lead, got %+v", chResp.Lead)
	}

	page, err := client.Leads.Query(ctx, &autotouch.QueryLeadsRequest{
		Search:       "acme.com",
		Limit:        10,
		IncludeCount: autotouch.Bool(true),
	})
	if err != nil {
		t.Fatalf("Leads.Query failed: %v", err)
	}
	if len(page.Leads) != 1 || page.Leads[0].PrimaryEmail() != "alex@acme.com" {
		t.Fatalf("unexpected query page: %+v", page)
	}

	delResp, err := client.Leads.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("Leads.Delete failed: %v", err)
	}
	if !delResp.Success || delResp.DeletedCount == nil || *delResp.DeletedCount != 1 {
		t.Fatalf("unexpected delete response: %+v", delResp)
	}

	if len(calls) != 6 {
		t.Fatalf("expected 6 API calls, got %d: %v", len(calls), calls)
	}
}

func TestLeadsUpsertByEmail(t *testing.T) {
	t.Run("updates existing lead matched via email_addresses", func(t *testing.T) {
		var updated bool
		client, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Method + " " + r.URL.Path {
			case "POST /leads/query":
				_, _ = w.Write([]byte(`{
					"leads": [{
						"id": "lead_existing",
						"email_addresses": [{"address": "Alex@Acme.com"}]
					}]
				}`))
			case "PUT /leads/lead_existing":
				updated = true
				body := decodeJSONBody(t, r)
				if body["title"] != "CRO" {
					t.Errorf("expected title CRO, got %+v", body)
				}
				_, _ = w.Write([]byte(`{"id": "lead_existing", "title": "CRO"}`))
			default:
				t.Errorf("unexpected call: %s %s", r.Method, r.URL.Path)
			}
		})

		lead, err := client.Leads.UpsertByEmail(context.Background(), "alex@acme.com", &autotouch.CreateLeadRequest{
			Title: "CRO",
		})
		if err != nil {
			t.Fatalf("UpsertByEmail failed: %v", err)
		}
		if !updated || lead.ID != "lead_existing" || lead.Title != "CRO" {
			t.Fatalf("unexpected upsert result: updated=%v lead=%+v", updated, lead)
		}
	})

	t.Run("creates new lead when no match exists", func(t *testing.T) {
		var created bool
		client, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Method + " " + r.URL.Path {
			case "POST /leads/query":
				_, _ = w.Write([]byte(`{"leads": []}`))
			case "POST /leads/":
				created = true
				body := decodeJSONBody(t, r)
				if body["email"] != "new@acme.com" || body["first_name"] != "Jordan" {
					t.Errorf("unexpected create body: %+v", body)
				}
				_, _ = w.Write([]byte(`{"id": "lead_new", "email": "new@acme.com", "first_name": "Jordan"}`))
			default:
				t.Errorf("unexpected call: %s %s", r.Method, r.URL.Path)
			}
		})

		lead, err := client.Leads.UpsertByEmail(context.Background(), "new@acme.com", &autotouch.CreateLeadRequest{
			FirstName: "Jordan",
		})
		if err != nil {
			t.Fatalf("UpsertByEmail failed: %v", err)
		}
		if !created || lead.ID != "lead_new" {
			t.Fatalf("unexpected upsert create result: created=%v lead=%+v", created, lead)
		}
	})
}

func TestCompaniesCRUD(t *testing.T) {
	client, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "POST /companies/":
			body := decodeJSONBody(t, r)
			if body["name"] != "Acme Corp" || body["domain"] != "acme.com" || body["employee_count"] != "120" {
				t.Errorf("unexpected create company payload: %+v", body)
			}
			_, _ = w.Write([]byte(`{
				"id": "comp_1",
				"name": "Acme Corp",
				"domain": "acme.com",
				"industry": "Software",
				"employee_count": 120
			}`))
		case "GET /companies/comp_1":
			_, _ = w.Write([]byte(`{
				"id": "comp_1",
				"name": "Acme Corp",
				"domain": "acme.com",
				"employee_count": "120"
			}`))
		case "PATCH /companies/comp_1":
			body := decodeJSONBody(t, r)
			if body["industry"] != "B2B SaaS" {
				t.Errorf("unexpected patch payload: %+v", body)
			}
			if _, hasDomain := body["domain"]; hasDomain {
				t.Errorf("company update must not send domain")
			}
			_, _ = w.Write([]byte(`{
				"id": "comp_1",
				"name": "Acme Corp",
				"domain": "acme.com",
				"industry": "B2B SaaS"
			}`))
		case "POST /companies/query":
			body := decodeJSONBody(t, r)
			if body["search"] != "acme.com" || body["qualified_only"] != false || body["limit"] != float64(25) {
				t.Errorf("unexpected company query payload: %+v", body)
			}
			_, _ = w.Write([]byte(`{
				"companies": [{"id": "comp_1", "name": "Acme Corp", "domain": "acme.com"}],
				"has_more": false,
				"total": 1
			}`))
		case "POST /companies/delete":
			body := decodeJSONBody(t, r)
			sel, _ := body["selection"].(map[string]any)
			ids, _ := sel["ids"].([]any)
			if sel["mode"] != "ids" || len(ids) != 1 || ids[0] != "comp_1" {
				t.Errorf("unexpected company delete payload: %+v", body)
			}
			_, _ = w.Write([]byte(`{"success": true, "status": "queued", "operation_run_id": "op_1"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	ctx := context.Background()

	created, err := client.Companies.Create(ctx, &autotouch.CreateCompanyRequest{
		Name:          "Acme Corp",
		Domain:        "acme.com",
		Industry:      "Software",
		EmployeeCount: "120",
	})
	if err != nil {
		t.Fatalf("Companies.Create failed: %v", err)
	}
	if created.ID != "comp_1" || created.EmployeeCount != "120" {
		t.Fatalf("unexpected created company: %+v", created)
	}

	fetched, err := client.Companies.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Companies.Get failed: %v", err)
	}
	if fetched.EmployeeCount != "120" {
		t.Fatalf("unexpected EmployeeCount: %q", fetched.EmployeeCount)
	}

	updated, err := client.Companies.Update(ctx, created.ID, &autotouch.UpdateCompanyRequest{
		Industry: "B2B SaaS",
	})
	if err != nil {
		t.Fatalf("Companies.Update failed: %v", err)
	}
	if updated.Industry != "B2B SaaS" {
		t.Fatalf("unexpected industry: %q", updated.Industry)
	}

	page, err := client.Companies.Query(ctx, &autotouch.QueryCompaniesRequest{
		Search: "acme.com",
	})
	if err != nil {
		t.Fatalf("Companies.Query failed: %v", err)
	}
	if len(page.Companies) != 1 || page.Companies[0].ID != "comp_1" {
		t.Fatalf("unexpected companies query page: %+v", page)
	}

	delResp, err := client.Companies.Delete(ctx, created.ID)
	if err != nil {
		t.Fatalf("Companies.Delete failed: %v", err)
	}
	if !delResp.Success || delResp.OperationRunID != "op_1" {
		t.Fatalf("unexpected delete response: %+v", delResp)
	}
}

func TestAPIErrorHandling(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantMsg    string
		check      func(*autotouch.APIError) bool
	}{
		{
			name:       "401 string detail",
			statusCode: http.StatusUnauthorized,
			body:       `{"detail":"Invalid API key"}`,
			wantMsg:    "Invalid API key",
			check:      func(e *autotouch.APIError) bool { return e.IsAuthError() },
		},
		{
			name:       "403 forbidden",
			statusCode: http.StatusForbidden,
			body:       `{"detail":{"message":"Missing scope leads:write"}}`,
			wantMsg:    "Missing scope leads:write",
			check:      func(e *autotouch.APIError) bool { return e.IsForbidden() },
		},
		{
			name:       "404 not found",
			statusCode: http.StatusNotFound,
			body:       `{"detail":"Lead not found"}`,
			wantMsg:    "Lead not found",
			check:      func(e *autotouch.APIError) bool { return e.IsNotFound() },
		},
		{
			name:       "422 validation list",
			statusCode: http.StatusUnprocessableEntity,
			body:       `{"detail":[{"msg":"field required"},{"msg":"invalid domain"}]}`,
			wantMsg:    "field required; invalid domain",
			check:      func(e *autotouch.APIError) bool { return e.IsValidationError() },
		},
		{
			name:       "429 rate limited",
			statusCode: http.StatusTooManyRequests,
			body:       `{"message":"Rate limit exceeded"}`,
			wantMsg:    "Rate limit exceeded",
			check:      func(e *autotouch.APIError) bool { return e.IsRateLimited() },
		},
		{
			name:       "503 server error plain text",
			statusCode: http.StatusServiceUnavailable,
			body:       `Service temporarily unavailable`,
			wantMsg:    "Service temporarily unavailable",
			check:      func(e *autotouch.APIError) bool { return e.IsServerError() },
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-Request-Id", "req_test")
				w.WriteHeader(tc.statusCode)
				_, _ = w.Write([]byte(tc.body))
			})

			_, err := client.Auth.Check(context.Background())
			if err == nil {
				t.Fatal("expected error, got nil")
			}

			var apiErr *autotouch.APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("expected *APIError, got %T: %v", err, err)
			}
			if apiErr.StatusCode != tc.statusCode {
				t.Errorf("status = %d, want %d", apiErr.StatusCode, tc.statusCode)
			}
			if apiErr.Message != tc.wantMsg {
				t.Errorf("message = %q, want %q", apiErr.Message, tc.wantMsg)
			}
			if !tc.check(apiErr) {
				t.Errorf("predicate check failed for %+v", apiErr)
			}
			if apiErr.Headers.Get("X-Request-Id") != "req_test" {
				t.Errorf("missing response header on APIError")
			}
		})
	}
}

func TestInputValidationAndConcurrency(t *testing.T) {
	client, _ := newTestServerClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"email":"rep@acme.com"}`))
	})

	ctx := context.Background()
	if _, err := client.Leads.Get(ctx, "  "); err == nil {
		t.Fatal("expected error for empty leadID")
	}
	if _, err := client.Leads.Delete(ctx); err == nil {
		t.Fatal("expected error for empty leadIDs")
	}
	if _, err := client.Leads.AddContactChannels(ctx, "lead_1", &autotouch.ContactChannelsRequest{}); err == nil {
		t.Fatal("expected error for empty contact channels")
	}
	if _, err := client.Companies.Get(ctx, ""); err == nil {
		t.Fatal("expected error for empty companyID")
	}
	if _, err := client.Companies.Delete(ctx, " "); err == nil {
		t.Fatal("expected error for blank companyIDs")
	}

	// Verify concurrent use is race-free under -race.
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := client.Auth.Check(ctx); err != nil {
				t.Errorf("concurrent Auth.Check failed: %v", err)
			}
		}()
	}
	wg.Wait()
}
