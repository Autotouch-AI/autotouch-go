// Package autotouch provides the official Go SDK for the Autotouch AI REST API.
//
// Autotouch is the AI-first sales engagement platform that brings all the right
// outbound context into one place for growing sales teams. Account research,
// buying signals, verified emails and mobiles, multichannel sequences, a
// parallel dialer (up to 6 lines), and CRM history live together so AI agents
// and reps work from the full picture, whether you automate outreach or have
// reps review and approve drafts.
//
// This package has zero external runtime dependencies and targets Go 1.21+.
//
// # Authentication
//
// Generate a scoped Developer API Key in Autotouch (Settings -> Developer API Keys)
// at https://app.autotouch.ai. See the API quickstart at
// https://www.autotouch.ai/docs/api/quickstart for required scopes such as
// leads:read, leads:write, companies:read, and companies:write.
//
// Pass the API key directly to [NewClient], or set the AUTOTOUCH_API_KEY
// environment variable and call [NewClientFromEnv]:
//
//	client, err := autotouch.NewClientFromEnv()
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	auth, err := client.Auth.Check(ctx)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(auth.Email, auth.GrantedScopes)
//
// # Services
//
// A [Client] exposes typed services for each resource group:
//
//   - [Client.Auth] — verify credentials and inspect granted scopes (GET /auth/check)
//   - [Client.Leads] — create, get, update scalar profile fields, add contact channels, query, upsert by email, and delete leads
//   - [Client.Companies] — create, get, update, query, and delete companies
//
// # Error Handling
//
// Non-2xx responses from the Autotouch API return an [*APIError], which can be
// inspected with [errors.As] and helper predicates such as [APIError.IsAuthError]:
//
//	var apiErr *autotouch.APIError
//	if errors.As(err, &apiErr) {
//	    if apiErr.IsAuthError() {
//	        // HTTP 401 — invalid, expired, or revoked API key
//	    }
//	    log.Printf("API error %d: %s", apiErr.StatusCode, apiErr.Message)
//	}
//
// # Links
//
//   - Autotouch AI: https://www.autotouch.ai
//   - REST API Quickstart: https://www.autotouch.ai/docs/api/quickstart
//   - Integrations: https://www.autotouch.ai/integrations
//   - Autotouch App: https://app.autotouch.ai
package autotouch
