package autotouch

import "context"

// AuthService provides endpoints for verifying credentials and inspecting
// granted API key scopes.
type AuthService struct {
	client *Client
}

// AuthCheckResponse is returned by [AuthService.Check] (GET /auth/check).
type AuthCheckResponse struct {
	OK                 bool     `json:"ok"`
	AuthType           string   `json:"auth_type,omitempty"`
	UserID             string   `json:"user_id,omitempty"`
	Email              string   `json:"email,omitempty"`
	OrganizationID     string   `json:"organization_id,omitempty"`
	APIKeyID           string   `json:"api_key_id,omitempty"`
	APIKeyName         string   `json:"api_key_name,omitempty"`
	GrantedScopes      []string `json:"granted_scopes,omitempty"`
	MissingSalesScopes []string `json:"missing_sales_scopes,omitempty"`
}

// Check verifies the configured Developer API Key via GET /auth/check and
// returns the authenticated user, organization, and granted scopes.
func (s *AuthService) Check(ctx context.Context) (*AuthCheckResponse, error) {
	var resp AuthCheckResponse
	if err := s.client.Do(ctx, "GET", "/auth/check", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
