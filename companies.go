package autotouch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// CompaniesService provides endpoints for creating, retrieving, updating,
// querying, and deleting companies.
type CompaniesService struct {
	client *Client
}

// Company represents a company record returned by the Autotouch API.
// Raw retains the full decoded JSON object for inspecting workspace-specific
// or future fields.
type Company struct {
	ID            string         `json:"id,omitempty"`
	Name          string         `json:"name,omitempty"`
	Domain        string         `json:"domain,omitempty"`
	Industry      string         `json:"industry,omitempty"`
	EmployeeCount FlexString     `json:"employee_count,omitempty"`
	Phone         string         `json:"phone,omitempty"`
	LinkedInURL   string         `json:"linkedin_url,omitempty"`
	Location      string         `json:"location,omitempty"`
	City          string         `json:"city,omitempty"`
	State         string         `json:"state,omitempty"`
	Country       string         `json:"country,omitempty"`
	ZipCode       string         `json:"zip_code,omitempty"`
	Timezone      string         `json:"timezone,omitempty"`
	CustomFields  map[string]any `json:"custom_fields,omitempty"`
	CreatedAt     string         `json:"created_at,omitempty"`
	UpdatedAt     string         `json:"updated_at,omitempty"`
	Raw           map[string]any `json:"-"`
}

// UnmarshalJSON populates typed Company fields and preserves the full JSON
// object in Raw. If the payload uses "_id" without "id", ID is populated from
// "_id".
func (c *Company) UnmarshalJSON(data []byte) error {
	type alias Company
	var decoded alias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*c = Company(decoded)
	c.Raw = raw
	if c.ID == "" {
		if fallback, ok := raw["_id"].(string); ok {
			c.ID = fallback
		}
	}
	return nil
}

// CreateCompanyRequest contains fields for creating a company via
// POST /companies/. EmployeeCount is serialized as a string as required by the
// Autotouch REST API.
type CreateCompanyRequest struct {
	Name          string         `json:"name,omitempty"`
	Domain        string         `json:"domain,omitempty"`
	Industry      string         `json:"industry,omitempty"`
	EmployeeCount string         `json:"employee_count,omitempty"`
	Phone         string         `json:"phone,omitempty"`
	LinkedInURL   string         `json:"linkedin_url,omitempty"`
	Location      string         `json:"location,omitempty"`
	City          string         `json:"city,omitempty"`
	State         string         `json:"state,omitempty"`
	Country       string         `json:"country,omitempty"`
	ZipCode       string         `json:"zip_code,omitempty"`
	Timezone      string         `json:"timezone,omitempty"`
	CustomFields  map[string]any `json:"custom_fields,omitempty"`
	// Extra supplies any additional top-level JSON fields to send.
	Extra map[string]any `json:"-"`
}

func (r *CreateCompanyRequest) toPayload() map[string]any {
	body := make(map[string]any)
	if r == nil {
		return body
	}
	setIfNonEmpty(body, "name", r.Name)
	setIfNonEmpty(body, "domain", r.Domain)
	setIfNonEmpty(body, "industry", r.Industry)
	setIfNonEmpty(body, "employee_count", r.EmployeeCount)
	setIfNonEmpty(body, "phone", r.Phone)
	setIfNonEmpty(body, "linkedin_url", r.LinkedInURL)
	setIfNonEmpty(body, "location", r.Location)
	setIfNonEmpty(body, "city", r.City)
	setIfNonEmpty(body, "state", r.State)
	setIfNonEmpty(body, "country", r.Country)
	setIfNonEmpty(body, "zip_code", r.ZipCode)
	setIfNonEmpty(body, "timezone", r.Timezone)
	if r.CustomFields != nil {
		body["custom_fields"] = r.CustomFields
	}
	mergeExtra(body, r.Extra)
	return body
}

// UpdateCompanyRequest contains mutable fields for updating a company via
// PATCH /companies/{company_id}. Company domain is immutable on update and is
// intentionally omitted.
type UpdateCompanyRequest struct {
	Name          string `json:"name,omitempty"`
	Industry      string `json:"industry,omitempty"`
	EmployeeCount string `json:"employee_count,omitempty"`
	Phone         string `json:"phone,omitempty"`
	LinkedInURL   string `json:"linkedin_url,omitempty"`
	Location      string `json:"location,omitempty"`
	City          string `json:"city,omitempty"`
	State         string `json:"state,omitempty"`
	Country       string `json:"country,omitempty"`
	ZipCode       string `json:"zip_code,omitempty"`
	Timezone      string `json:"timezone,omitempty"`
	// Extra supplies any additional top-level JSON fields to send.
	Extra map[string]any `json:"-"`
}

func (r *UpdateCompanyRequest) toPayload() map[string]any {
	body := make(map[string]any)
	if r == nil {
		return body
	}
	setIfNonEmpty(body, "name", r.Name)
	setIfNonEmpty(body, "industry", r.Industry)
	setIfNonEmpty(body, "employee_count", r.EmployeeCount)
	setIfNonEmpty(body, "phone", r.Phone)
	setIfNonEmpty(body, "linkedin_url", r.LinkedInURL)
	setIfNonEmpty(body, "location", r.Location)
	setIfNonEmpty(body, "city", r.City)
	setIfNonEmpty(body, "state", r.State)
	setIfNonEmpty(body, "country", r.Country)
	setIfNonEmpty(body, "zip_code", r.ZipCode)
	setIfNonEmpty(body, "timezone", r.Timezone)
	mergeExtra(body, r.Extra)
	return body
}

// QueryCompaniesRequest configures a company query via POST /companies/query.
type QueryCompaniesRequest struct {
	Search        string         `json:"search,omitempty"`
	QualifiedOnly bool           `json:"qualified_only"`
	Filter        map[string]any `json:"filter,omitempty"`
	Sort          string         `json:"sort,omitempty"`
	Order         string         `json:"order,omitempty"`
	Limit         int            `json:"limit,omitempty"`
	Offset        *int           `json:"offset,omitempty"`
	Cursor        string         `json:"cursor,omitempty"`
	IncludeMemory *bool          `json:"include_memory,omitempty"`
	Columns       []string       `json:"columns,omitempty"`
	// Extra supplies any additional top-level JSON fields to send.
	Extra map[string]any `json:"-"`
}

// QueryCompaniesResponse is returned by [CompaniesService.Query]
// (POST /companies/query).
type QueryCompaniesResponse struct {
	Companies  []Company `json:"companies"`
	NextCursor string    `json:"next_cursor,omitempty"`
	HasMore    bool      `json:"has_more"`
	TotalCount *int      `json:"total_count,omitempty"`
	Total      *int      `json:"total,omitempty"`
}

// Create creates a new company via POST /companies/.
func (s *CompaniesService) Create(ctx context.Context, req *CreateCompanyRequest) (*Company, error) {
	var company Company
	if err := s.client.Do(ctx, "POST", "/companies/", req.toPayload(), &company); err != nil {
		return nil, err
	}
	return &company, nil
}

// Get fetches a single company by ID via GET /companies/{company_id}.
func (s *CompaniesService) Get(ctx context.Context, companyID string) (*Company, error) {
	id, err := requireNonEmpty(companyID, "companyID")
	if err != nil {
		return nil, err
	}
	var company Company
	path := "/companies/" + url.PathEscape(id)
	if err := s.client.Do(ctx, "GET", path, nil, &company); err != nil {
		return nil, err
	}
	return &company, nil
}

// Update updates mutable fields on an existing company via
// PATCH /companies/{company_id}.
func (s *CompaniesService) Update(ctx context.Context, companyID string, req *UpdateCompanyRequest) (*Company, error) {
	id, err := requireNonEmpty(companyID, "companyID")
	if err != nil {
		return nil, err
	}
	var company Company
	path := "/companies/" + url.PathEscape(id)
	if err := s.client.Do(ctx, "PATCH", path, req.toPayload(), &company); err != nil {
		return nil, err
	}
	return &company, nil
}

// Query searches, filters, and paginates companies via POST /companies/query.
func (s *CompaniesService) Query(ctx context.Context, req *QueryCompaniesRequest) (*QueryCompaniesResponse, error) {
	if req == nil {
		req = &QueryCompaniesRequest{}
	}
	limit := req.Limit
	if limit == 0 {
		limit = 25
	}
	if limit < 0 {
		return nil, fmt.Errorf("autotouch: limit must be at least 1")
	}

	body := map[string]any{
		"qualified_only": req.QualifiedOnly,
		"limit":          limit,
	}
	setIfNonEmpty(body, "search", req.Search)
	if req.Filter != nil {
		body["filter"] = req.Filter
	}
	setIfNonEmpty(body, "sort", req.Sort)
	setIfNonEmpty(body, "order", req.Order)
	if req.Offset != nil {
		body["offset"] = *req.Offset
	}
	if cursor := strings.TrimSpace(req.Cursor); cursor != "" {
		body["cursor"] = cursor
	}
	if req.IncludeMemory != nil {
		body["include_memory"] = *req.IncludeMemory
	}
	if len(req.Columns) > 0 {
		body["columns"] = req.Columns
	}
	mergeExtra(body, req.Extra)

	var resp QueryCompaniesResponse
	if err := s.client.Do(ctx, "POST", "/companies/query", body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Delete removes one or more companies by ID via POST /companies/delete.
func (s *CompaniesService) Delete(ctx context.Context, companyIDs ...string) (*DeleteResponse, error) {
	ids, err := normalizeIDs(companyIDs, "companyIDs")
	if err != nil {
		return nil, err
	}
	body := map[string]any{
		"selection": map[string]any{
			"mode": "ids",
			"ids":  ids,
		},
	}
	var resp DeleteResponse
	if err := s.client.Do(ctx, "POST", "/companies/delete", body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
