package autotouch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// LeadsService provides endpoints for creating, retrieving, updating, querying,
// upserting, managing contact channels for, and deleting leads.
type LeadsService struct {
	client *Client
}

// EmailAddress represents an email entry attached to a [Lead].
type EmailAddress struct {
	Address   string `json:"address,omitempty"`
	Email     string `json:"email,omitempty"`
	Type      string `json:"type,omitempty"`
	Status    string `json:"status,omitempty"`
	IsPrimary bool   `json:"is_primary,omitempty"`
	Primary   bool   `json:"primary,omitempty"`
	Verified  bool   `json:"verified,omitempty"`
}

// Value returns the email address string from Address or Email.
func (e EmailAddress) Value() string {
	if s := strings.TrimSpace(e.Address); s != "" {
		return s
	}
	return strings.TrimSpace(e.Email)
}

// UnmarshalJSON accepts either a JSON string or an email object.
func (e *EmailAddress) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var raw string
	if err := json.Unmarshal(trimmed, &raw); err == nil {
		e.Address = raw
		return nil
	}
	type alias EmailAddress
	var obj alias
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return err
	}
	*e = EmailAddress(obj)
	return nil
}

// PhoneNumber represents a phone number entry attached to a [Lead].
type PhoneNumber struct {
	Number    string `json:"number,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Type      string `json:"type,omitempty"`
	Status    string `json:"status,omitempty"`
	IsPrimary bool   `json:"is_primary,omitempty"`
	Primary   bool   `json:"primary,omitempty"`
}

// Value returns the phone number string from Number or Phone.
func (p PhoneNumber) Value() string {
	if s := strings.TrimSpace(p.Number); s != "" {
		return s
	}
	return strings.TrimSpace(p.Phone)
}

// UnmarshalJSON accepts either a JSON string or a phone number object.
func (p *PhoneNumber) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var raw string
	if err := json.Unmarshal(trimmed, &raw); err == nil {
		p.Number = raw
		return nil
	}
	type alias PhoneNumber
	var obj alias
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return err
	}
	*p = PhoneNumber(obj)
	return nil
}

// Lead represents a lead record returned by the Autotouch API.
// Raw retains the full decoded JSON object for inspecting workspace-specific
// or future fields.
type Lead struct {
	ID             string         `json:"id,omitempty"`
	Email          string         `json:"email,omitempty"`
	FirstName      string         `json:"first_name,omitempty"`
	LastName       string         `json:"last_name,omitempty"`
	FullName       string         `json:"full_name,omitempty"`
	Title          string         `json:"title,omitempty"`
	CompanyName    string         `json:"company_name,omitempty"`
	CompanyDomain  string         `json:"company_domain,omitempty"`
	CompanyID      string         `json:"company_id,omitempty"`
	LinkedInURL    string         `json:"linkedin_url,omitempty"`
	PhoneNumber    string         `json:"phone_number,omitempty"`
	PrimaryPhone   string         `json:"primary_phone,omitempty"`
	EmailAddresses []EmailAddress `json:"email_addresses,omitempty"`
	PhoneNumbers   []PhoneNumber  `json:"phone_numbers,omitempty"`
	City           string         `json:"city,omitempty"`
	State          string         `json:"state,omitempty"`
	Country        string         `json:"country,omitempty"`
	Location       string         `json:"location,omitempty"`
	LeadStatus     string         `json:"lead_status,omitempty"`
	Notes          string         `json:"notes,omitempty"`
	CustomFields   map[string]any `json:"custom_fields,omitempty"`
	CreatedAt      string         `json:"created_at,omitempty"`
	UpdatedAt      string         `json:"updated_at,omitempty"`
	Raw            map[string]any `json:"-"`
}

// UnmarshalJSON populates typed Lead fields and preserves the full JSON object
// in Raw. If the payload uses "_id" without "id", ID is populated from "_id".
func (l *Lead) UnmarshalJSON(data []byte) error {
	type alias Lead
	var decoded alias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*l = Lead(decoded)
	l.Raw = raw
	if l.ID == "" {
		if fallback, ok := raw["_id"].(string); ok {
			l.ID = fallback
		}
	}
	return nil
}

// PrimaryEmail returns the lead's primary email address, checking Email first
// and then EmailAddresses (preferring entries marked primary).
func (l *Lead) PrimaryEmail() string {
	if l == nil {
		return ""
	}
	if s := strings.TrimSpace(l.Email); s != "" {
		return s
	}
	var first string
	for _, entry := range l.EmailAddresses {
		val := entry.Value()
		if val == "" {
			continue
		}
		if entry.IsPrimary || entry.Primary {
			return val
		}
		if first == "" {
			first = val
		}
	}
	return first
}

// MatchesEmail reports whether the lead has an email matching target
// (case-insensitive) in Email or EmailAddresses.
func (l *Lead) MatchesEmail(target string) bool {
	if l == nil {
		return false
	}
	needle := strings.ToLower(strings.TrimSpace(target))
	if needle == "" {
		return false
	}
	if strings.ToLower(strings.TrimSpace(l.Email)) == needle {
		return true
	}
	for _, entry := range l.EmailAddresses {
		if strings.ToLower(entry.Value()) == needle {
			return true
		}
	}
	return false
}

// CreateLeadRequest contains fields for creating a lead via POST /leads/.
type CreateLeadRequest struct {
	Email          string         `json:"email,omitempty"`
	FirstName      string         `json:"first_name,omitempty"`
	LastName       string         `json:"last_name,omitempty"`
	Title          string         `json:"title,omitempty"`
	CompanyName    string         `json:"company_name,omitempty"`
	CompanyDomain  string         `json:"company_domain,omitempty"`
	LinkedInURL    string         `json:"linkedin_url,omitempty"`
	PhoneNumber    string         `json:"phone_number,omitempty"`
	PrimaryPhone   string         `json:"primary_phone,omitempty"`
	EmailAddresses []EmailAddress `json:"email_addresses,omitempty"`
	PhoneNumbers   []PhoneNumber  `json:"phone_numbers,omitempty"`
	City           string         `json:"city,omitempty"`
	State          string         `json:"state,omitempty"`
	Country        string         `json:"country,omitempty"`
	Location       string         `json:"location,omitempty"`
	LeadStatus     string         `json:"lead_status,omitempty"`
	Notes          string         `json:"notes,omitempty"`
	CustomFields   map[string]any `json:"custom_fields,omitempty"`
	// Extra supplies any additional top-level JSON fields to send.
	Extra map[string]any `json:"-"`
}

func (r *CreateLeadRequest) toPayload() map[string]any {
	body := make(map[string]any)
	if r == nil {
		return body
	}
	setIfNonEmpty(body, "email", r.Email)
	setIfNonEmpty(body, "first_name", r.FirstName)
	setIfNonEmpty(body, "last_name", r.LastName)
	setIfNonEmpty(body, "title", r.Title)
	setIfNonEmpty(body, "company_name", r.CompanyName)
	setIfNonEmpty(body, "company_domain", r.CompanyDomain)
	setIfNonEmpty(body, "linkedin_url", r.LinkedInURL)
	setIfNonEmpty(body, "phone_number", r.PhoneNumber)
	setIfNonEmpty(body, "primary_phone", r.PrimaryPhone)
	if len(r.EmailAddresses) > 0 {
		body["email_addresses"] = r.EmailAddresses
	}
	if len(r.PhoneNumbers) > 0 {
		body["phone_numbers"] = r.PhoneNumbers
	}
	setIfNonEmpty(body, "city", r.City)
	setIfNonEmpty(body, "state", r.State)
	setIfNonEmpty(body, "country", r.Country)
	setIfNonEmpty(body, "location", r.Location)
	setIfNonEmpty(body, "lead_status", r.LeadStatus)
	setIfNonEmpty(body, "notes", r.Notes)
	if r.CustomFields != nil {
		body["custom_fields"] = r.CustomFields
	}
	mergeExtra(body, r.Extra)
	return body
}

// UpdateLeadRequest contains scalar profile fields for updating an existing
// lead via PUT /leads/{lead_id}. To add emails or phone numbers to an existing
// lead, use [LeadsService.AddContactChannels].
type UpdateLeadRequest struct {
	FirstName     string `json:"first_name,omitempty"`
	LastName      string `json:"last_name,omitempty"`
	Title         string `json:"title,omitempty"`
	CompanyName   string `json:"company_name,omitempty"`
	CompanyDomain string `json:"company_domain,omitempty"`
	LinkedInURL   string `json:"linkedin_url,omitempty"`
	City          string `json:"city,omitempty"`
	State         string `json:"state,omitempty"`
	Country       string `json:"country,omitempty"`
	Location      string `json:"location,omitempty"`
	LeadStatus    string `json:"lead_status,omitempty"`
	Notes         string `json:"notes,omitempty"`
	// Extra supplies any additional top-level JSON fields to send.
	Extra map[string]any `json:"-"`
}

func (r *UpdateLeadRequest) toPayload() map[string]any {
	body := make(map[string]any)
	if r == nil {
		return body
	}
	setIfNonEmpty(body, "first_name", r.FirstName)
	setIfNonEmpty(body, "last_name", r.LastName)
	setIfNonEmpty(body, "title", r.Title)
	setIfNonEmpty(body, "company_name", r.CompanyName)
	setIfNonEmpty(body, "company_domain", r.CompanyDomain)
	setIfNonEmpty(body, "linkedin_url", r.LinkedInURL)
	setIfNonEmpty(body, "city", r.City)
	setIfNonEmpty(body, "state", r.State)
	setIfNonEmpty(body, "country", r.Country)
	setIfNonEmpty(body, "location", r.Location)
	setIfNonEmpty(body, "lead_status", r.LeadStatus)
	setIfNonEmpty(body, "notes", r.Notes)
	mergeExtra(body, r.Extra)
	return body
}

// ContactChannelsRequest adds emails and/or phone numbers to an existing lead
// via POST /leads/{lead_id}/contact-channels without replacing existing arrays.
type ContactChannelsRequest struct {
	// Emails are plain email strings to merge onto the lead.
	Emails []string `json:"emails,omitempty"`
	// Phones are plain phone strings to merge onto the lead.
	Phones []string `json:"phones,omitempty"`
	// EmailEntries allows passing structured email objects instead of Emails.
	EmailEntries []EmailAddress `json:"-"`
	// PhoneEntries allows passing structured phone objects instead of Phones.
	PhoneEntries []PhoneNumber `json:"-"`
}

func (r *ContactChannelsRequest) toPayload() (map[string]any, error) {
	if r == nil {
		return nil, fmt.Errorf("autotouch: contact channels request must not be nil")
	}
	if len(r.Emails) > 0 && len(r.EmailEntries) > 0 {
		return nil, fmt.Errorf("autotouch: specify Emails or EmailEntries, not both")
	}
	if len(r.Phones) > 0 && len(r.PhoneEntries) > 0 {
		return nil, fmt.Errorf("autotouch: specify Phones or PhoneEntries, not both")
	}

	body := make(map[string]any)
	if len(r.Emails) > 0 {
		body["emails"] = r.Emails
	} else if len(r.EmailEntries) > 0 {
		body["emails"] = r.EmailEntries
	}
	if len(r.Phones) > 0 {
		body["phones"] = r.Phones
	} else if len(r.PhoneEntries) > 0 {
		body["phones"] = r.PhoneEntries
	}
	if len(body) == 0 {
		return nil, fmt.Errorf("autotouch: provide at least one email or phone contact channel")
	}
	return body, nil
}

// ContactChannelsResponse is returned by [LeadsService.AddContactChannels].
type ContactChannelsResponse struct {
	Lead *Lead          `json:"lead,omitempty"`
	Raw  map[string]any `json:"-"`
}

// UnmarshalJSON populates Lead and preserves the raw response payload.
func (r *ContactChannelsResponse) UnmarshalJSON(data []byte) error {
	type alias ContactChannelsResponse
	var decoded alias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*r = ContactChannelsResponse(decoded)
	r.Raw = raw
	return nil
}

// SortSpec specifies a sort field and direction for [QueryLeadsRequest].
type SortSpec struct {
	Field string `json:"field"`
	Order string `json:"order,omitempty"`
}

// QueryLeadsRequest configures a lead search/filter query via POST /leads/query.
type QueryLeadsRequest struct {
	Search              string         `json:"search,omitempty"`
	Filter              map[string]any `json:"filter,omitempty"`
	Sort                []SortSpec     `json:"sort,omitempty"`
	Limit               int            `json:"-"`
	Cursor              string         `json:"-"`
	IncludeCount        *bool          `json:"include_count,omitempty"`
	IncludeResearchData *bool          `json:"include_research_data,omitempty"`
	VisibleColumns      []string       `json:"visible_columns,omitempty"`
	// Extra supplies any additional top-level JSON fields to send.
	Extra map[string]any `json:"-"`
}

// QueryLeadsResponse is returned by [LeadsService.Query] (POST /leads/query).
type QueryLeadsResponse struct {
	Leads      []Lead `json:"leads"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
	TotalCount *int   `json:"total_count,omitempty"`
}

// DeleteResponse is returned by [LeadsService.Delete] and
// [CompaniesService.Delete].
type DeleteResponse struct {
	Success        bool           `json:"success,omitempty"`
	Status         string         `json:"status,omitempty"`
	JobID          string         `json:"job_id,omitempty"`
	TaskID         string         `json:"task_id,omitempty"`
	OperationRunID string         `json:"operation_run_id,omitempty"`
	MatchedCount   *int           `json:"matched_count,omitempty"`
	QueuedCount    *int           `json:"queued_count,omitempty"`
	DeletedCount   *int           `json:"deleted_count,omitempty"`
	Message        string         `json:"message,omitempty"`
	Raw            map[string]any `json:"-"`
}

// UnmarshalJSON populates typed DeleteResponse fields and retains Raw.
func (r *DeleteResponse) UnmarshalJSON(data []byte) error {
	type alias DeleteResponse
	var decoded alias
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*r = DeleteResponse(decoded)
	r.Raw = raw
	return nil
}

// Create creates a new lead via POST /leads/.
func (s *LeadsService) Create(ctx context.Context, req *CreateLeadRequest) (*Lead, error) {
	var lead Lead
	if err := s.client.Do(ctx, "POST", "/leads/", req.toPayload(), &lead); err != nil {
		return nil, err
	}
	return &lead, nil
}

// Get fetches a single lead by ID via GET /leads/{lead_id}.
func (s *LeadsService) Get(ctx context.Context, leadID string) (*Lead, error) {
	id, err := requireNonEmpty(leadID, "leadID")
	if err != nil {
		return nil, err
	}
	var lead Lead
	path := "/leads/" + url.PathEscape(id)
	if err := s.client.Do(ctx, "GET", path, nil, &lead); err != nil {
		return nil, err
	}
	return &lead, nil
}

// Update updates scalar profile fields on an existing lead via
// PUT /leads/{lead_id}. To merge additional email addresses or phone numbers,
// call [LeadsService.AddContactChannels].
func (s *LeadsService) Update(ctx context.Context, leadID string, req *UpdateLeadRequest) (*Lead, error) {
	id, err := requireNonEmpty(leadID, "leadID")
	if err != nil {
		return nil, err
	}
	var lead Lead
	path := "/leads/" + url.PathEscape(id)
	if err := s.client.Do(ctx, "PUT", path, req.toPayload(), &lead); err != nil {
		return nil, err
	}
	return &lead, nil
}

// AddContactChannels merges one or more email addresses or phone numbers onto
// an existing lead via POST /leads/{lead_id}/contact-channels.
func (s *LeadsService) AddContactChannels(ctx context.Context, leadID string, req *ContactChannelsRequest) (*ContactChannelsResponse, error) {
	id, err := requireNonEmpty(leadID, "leadID")
	if err != nil {
		return nil, err
	}
	payload, err := req.toPayload()
	if err != nil {
		return nil, err
	}
	var resp ContactChannelsResponse
	path := "/leads/" + url.PathEscape(id) + "/contact-channels"
	if err := s.client.Do(ctx, "POST", path, payload, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Query searches, filters, and paginates leads via POST /leads/query.
// Emails on returned leads are typically populated in lead.EmailAddresses
// (accessible via [Lead.PrimaryEmail]).
func (s *LeadsService) Query(ctx context.Context, req *QueryLeadsRequest) (*QueryLeadsResponse, error) {
	if req == nil {
		req = &QueryLeadsRequest{}
	}
	limit := req.Limit
	if limit == 0 {
		limit = 25
	}
	if limit < 0 {
		return nil, fmt.Errorf("autotouch: limit must be at least 1")
	}

	pagination := map[string]any{"limit": limit}
	if cursor := strings.TrimSpace(req.Cursor); cursor != "" {
		pagination["cursor"] = cursor
	}

	body := map[string]any{"pagination": pagination}
	setIfNonEmpty(body, "search", req.Search)
	if req.Filter != nil {
		body["filter"] = req.Filter
	}
	if len(req.Sort) > 0 {
		body["sort"] = req.Sort
	}
	if req.IncludeCount != nil {
		body["include_count"] = *req.IncludeCount
	}
	if req.IncludeResearchData != nil {
		body["include_research_data"] = *req.IncludeResearchData
	}
	if len(req.VisibleColumns) > 0 {
		body["visible_columns"] = req.VisibleColumns
	}
	mergeExtra(body, req.Extra)

	var resp QueryLeadsResponse
	if err := s.client.Do(ctx, "POST", "/leads/query", body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpsertByEmail finds a lead by exact, case-insensitive email match (checking
// both Email and EmailAddresses) and updates its scalar profile fields via
// PUT /leads/{lead_id}, or creates a new lead via POST /leads/ if none matches.
func (s *LeadsService) UpsertByEmail(ctx context.Context, email string, req *CreateLeadRequest) (*Lead, error) {
	normalizedEmail, err := requireNonEmpty(email, "email")
	if err != nil {
		return nil, err
	}

	page, err := s.Query(ctx, &QueryLeadsRequest{
		Search: normalizedEmail,
		Limit:  25,
	})
	if err != nil {
		return nil, err
	}

	for i := range page.Leads {
		candidate := page.Leads[i]
		if candidate.MatchesEmail(normalizedEmail) && candidate.ID != "" {
			if req == nil {
				return &candidate, nil
			}
			updateReq := &UpdateLeadRequest{
				FirstName:     req.FirstName,
				LastName:      req.LastName,
				Title:         req.Title,
				CompanyName:   req.CompanyName,
				CompanyDomain: req.CompanyDomain,
				LinkedInURL:   req.LinkedInURL,
				City:          req.City,
				State:         req.State,
				Country:       req.Country,
				Location:      req.Location,
				LeadStatus:    req.LeadStatus,
				Notes:         req.Notes,
				Extra:         req.Extra,
			}
			if len(updateReq.toPayload()) == 0 {
				return &candidate, nil
			}
			return s.Update(ctx, candidate.ID, updateReq)
		}
	}

	var createReq CreateLeadRequest
	if req != nil {
		createReq = *req
	}
	createReq.Email = normalizedEmail
	return s.Create(ctx, &createReq)
}

// Delete deletes one or more leads by ID via POST /leads/delete.
func (s *LeadsService) Delete(ctx context.Context, leadIDs ...string) (*DeleteResponse, error) {
	ids, err := normalizeIDs(leadIDs, "leadIDs")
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
	if err := s.client.Do(ctx, "POST", "/leads/delete", body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func setIfNonEmpty(dst map[string]any, key, value string) {
	if value != "" {
		dst[key] = value
	}
}

func mergeExtra(dst map[string]any, extra map[string]any) {
	for k, v := range extra {
		if v != nil {
			dst[k] = v
		}
	}
}
