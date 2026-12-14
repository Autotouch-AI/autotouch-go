package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	autotouch "github.com/Autotouch-AI/autotouch-go"
)

func TestCLIVersionAndHelp(t *testing.T) {
	for _, args := range [][]string{{"--version"}, {"-v"}, {"version"}} {
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), args, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("args=%v: expected exit 0, got %d (stderr=%q)", args, code, stderr.String())
		}
		if got := strings.TrimSpace(stdout.String()); got != "autotouch "+version {
			t.Fatalf("args=%v: unexpected version output %q", args, got)
		}
	}

	for _, args := range [][]string{{}, {"--help"}, {"-h"}, {"help"}} {
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), args, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("args=%v: expected exit 0, got %d (stderr=%q)", args, code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "AUTOTOUCH_API_KEY") {
			t.Fatalf("args=%v: expected help output to mention AUTOTOUCH_API_KEY, got %q", args, stdout.String())
		}
	}
}

func TestCLIAuthCheck(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/auth/check" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer at_cli_key" {
			t.Errorf("unexpected auth header: %q", got)
		}
		if got := r.Header.Get("User-Agent"); !strings.HasPrefix(got, "autotouch-cli-go/") {
			t.Errorf("unexpected user-agent: %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"email":"rep@acme.com","granted_scopes":["leads:read","companies:read"]}`))
	}))
	defer srv.Close()

	t.Setenv(autotouch.EnvAPIKey, "at_cli_key")
	t.Setenv(autotouch.EnvBaseURL, srv.URL)

	var stdout, stderr bytes.Buffer
	code := run(context.Background(), []string{"auth", "check"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("expected exit 0, got %d (stderr=%q)", code, stderr.String())
	}

	var parsed autotouch.AuthCheckResponse
	if err := json.Unmarshal(stdout.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON output: %v\n%s", err, stdout.String())
	}
	if !parsed.OK || parsed.Email != "rep@acme.com" {
		t.Fatalf("unexpected auth check output: %+v", parsed)
	}
}

func TestCLILeadsQueryAndGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/leads/query":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode leads query body: %v", err)
			}
			if body["search"] != "acme.com" {
				t.Errorf("expected search=acme.com, got %v", body["search"])
			}
			if body["include_count"] != true {
				t.Errorf("expected include_count=true, got %v", body["include_count"])
			}
			pag, _ := body["pagination"].(map[string]any)
			if pag["limit"] != float64(10) {
				t.Errorf("expected limit=10, got %v", pag["limit"])
			}
			_, _ = w.Write([]byte(`{"leads":[{"id":"lead_1","first_name":"Alex","email_addresses":[{"address":"alex@acme.com","is_primary":true}]}],"has_more":false,"total_count":1}`))
		case r.Method == http.MethodGet && r.URL.Path == "/leads/lead_1":
			_, _ = w.Write([]byte(`{"id":"lead_1","first_name":"Alex","email":"alex@acme.com"}`))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	t.Setenv(autotouch.EnvAPIKey, "at_cli_key")

	var stdout, stderr bytes.Buffer
	code := run(context.Background(), []string{
		"leads", "query",
		"--search", "acme.com",
		"--limit", "10",
		"--include-count",
		"--base-url", srv.URL,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("leads query failed: exit %d, stderr=%q", code, stderr.String())
	}
	var page autotouch.QueryLeadsResponse
	if err := json.Unmarshal(stdout.Bytes(), &page); err != nil {
		t.Fatalf("invalid leads query JSON: %v", err)
	}
	if len(page.Leads) != 1 || page.Leads[0].ID != "lead_1" {
		t.Fatalf("unexpected leads query response: %+v", page)
	}

	stdout.Reset()
	stderr.Reset()
	code = run(context.Background(), []string{"leads", "get", "--base-url", srv.URL, "lead_1"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("leads get failed: exit %d, stderr=%q", code, stderr.String())
	}
	var lead autotouch.Lead
	if err := json.Unmarshal(stdout.Bytes(), &lead); err != nil {
		t.Fatalf("invalid leads get JSON: %v", err)
	}
	if lead.ID != "lead_1" {
		t.Fatalf("unexpected lead: %+v", lead)
	}
}

func TestCLICompaniesQueryAndGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/companies/query":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode companies query body: %v", err)
			}
			if body["search"] != "acme" || body["qualified_only"] != true || body["limit"] != float64(5) {
				t.Errorf("unexpected companies query body: %+v", body)
			}
			_, _ = w.Write([]byte(`{"companies":[{"id":"comp_1","name":"Acme Corp","domain":"acme.com"}],"has_more":false}`))
		case r.Method == http.MethodGet && r.URL.Path == "/companies/comp_1":
			_, _ = w.Write([]byte(`{"id":"comp_1","name":"Acme Corp","domain":"acme.com"}`))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	t.Setenv(autotouch.EnvAPIKey, "at_cli_key")
	t.Setenv(autotouch.EnvBaseURL, srv.URL)

	var stdout, stderr bytes.Buffer
	code := run(context.Background(), []string{"companies", "query", "--search", "acme", "--limit", "5", "--qualified-only"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("companies query failed: exit %d, stderr=%q", code, stderr.String())
	}
	var page autotouch.QueryCompaniesResponse
	if err := json.Unmarshal(stdout.Bytes(), &page); err != nil {
		t.Fatalf("invalid companies query JSON: %v", err)
	}
	if len(page.Companies) != 1 || page.Companies[0].Domain != "acme.com" {
		t.Fatalf("unexpected companies query response: %+v", page)
	}

	stdout.Reset()
	stderr.Reset()
	code = run(context.Background(), []string{"companies", "get", "comp_1"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("companies get failed: exit %d, stderr=%q", code, stderr.String())
	}
	var company autotouch.Company
	if err := json.Unmarshal(stdout.Bytes(), &company); err != nil {
		t.Fatalf("invalid companies get JSON: %v", err)
	}
	if company.ID != "comp_1" {
		t.Fatalf("unexpected company: %+v", company)
	}
}

func TestCLIErrors(t *testing.T) {
	t.Setenv(autotouch.EnvAPIKey, "")
	var stdout, stderr bytes.Buffer
	if code := run(context.Background(), []string{"auth", "check"}, &stdout, &stderr); code != 1 {
		t.Fatalf("expected exit 1 when API key missing, got %d", code)
	}
	if !strings.Contains(stderr.String(), "AUTOTOUCH_API_KEY") {
		t.Fatalf("expected missing API key message, got %q", stderr.String())
	}

	stderr.Reset()
	if code := run(context.Background(), []string{"unknown"}, &stdout, &stderr); code != 2 {
		t.Fatalf("expected exit 2 for unknown command, got %d", code)
	}
}
