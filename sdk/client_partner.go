package sdk

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ── Partner program (API 1.6.0-alpha) ──
//
// Two sides, each with its own right: the partner organization's owners and
// admins (/partners/…) and the customer organization's owner, or its owners
// and admins for the technicians (/organizations/{orgId}/partner…). Timestamps
// are `YYYY-MM-DD HH:MM:SS` in UTC, months `YYYY-MM-DD` (always the first).

// PartnerProfile is how a partner appears to its customers.
type PartnerProfile struct {
	OrganizationID string  `json:"organization_id"`
	DisplayName    string  `json:"display_name"`
	ContactPhone   *string `json:"contact_phone"`
	ContactEmail   *string `json:"contact_email"`
	ContactURL     *string `json:"contact_url"`
	PartnerSince   *string `json:"partner_since"`
	LogoSHA256     *string `json:"logo_sha256"`
}

// PartnerConditions is the partner's own read of its conditions (API 1.6.0-alpha,
// read only): the rate in force, the rates set for later months.
type PartnerConditions struct {
	DiscountPercent *float64       `json:"discount_percent"`
	ValidFrom       *string        `json:"valid_from"`
	Planned         []DiscountRate `json:"planned"`
	PartnerSince    *string        `json:"partner_since"`
}

// PartnerAlerts is where a partner's alerts go. The webhook secret is only in
// the answer to the PUT that made it (PartnerAlertsUpdate).
type PartnerAlerts struct {
	Emails           []string `json:"emails"`
	WebhookURL       *string  `json:"webhook_url"`
	WebhookSecretSet bool     `json:"webhook_secret_set"`
}

// InstallCode is an installation code; Code only in the answer to the create.
type InstallCode struct {
	ID                 string `json:"id"`
	ProjectID          string `json:"project_id"`
	Code               string `json:"code"`
	OperatingSystem    string `json:"operating_system"`
	ValidDays          int64  `json:"valid_days"`
	ExpiresAt          string `json:"expires_at"`
	DownloadURL        string `json:"download_url"`
	UsageCountLimit    *int64 `json:"usage_count_limit"`
	RateLimitPerMinute *int64 `json:"rate_limit_per_minute"`
	RateLimitPerHour   *int64 `json:"rate_limit_per_hour"`
}

// InstallCodeInfo is an installation code as the API lists and reads it:
// never the code, only its last four characters, and where it stands.
type InstallCodeInfo struct {
	ID                 string  `json:"id"`
	ProjectID          string  `json:"project_id"`
	CodeHint           string  `json:"code_hint"`
	OperatingSystem    string  `json:"operating_system"`
	State              string  `json:"state"`
	CreatedAt          string  `json:"created_at"`
	ExpiresAt          string  `json:"expires_at"`
	RedeemedAt         *string `json:"redeemed_at"`
	RevokedAt          *string `json:"revoked_at"`
	UsageCountLimit    *int64  `json:"usage_count_limit"`
	RateLimitPerMinute *int64  `json:"rate_limit_per_minute"`
	RateLimitPerHour   *int64  `json:"rate_limit_per_hour"`
}

// PartnerInvitation is an invitation link of a partner. Code and Link are only
// in the answer to the create: the portal keeps the code's hash.
// RecipientEmail is the account the invitation is for; null for one made
// before invitations had a recipient, which nobody can accept.
type PartnerInvitation struct {
	ID             string  `json:"id"`
	CodeHint       string  `json:"code_hint"`
	RecipientEmail *string `json:"recipient_email"`
	BillingMode    string  `json:"billing_mode"`
	Note           *string `json:"note"`
	State          string  `json:"state"`
	CreatedAt      *string `json:"created_at"`
	ExpiresAt      *string `json:"expires_at"`
	RedeemedAt     *string `json:"redeemed_at"`
	RevokedAt      *string `json:"revoked_at"`
	Code           string  `json:"code,omitempty"`
	Link           string  `json:"link,omitempty"`
}

// PartnerLink is what both sides see of a link between a customer and a
// partner; PartnerCustomer and OrganizationPartner add the other side's name.
type PartnerLink struct {
	LinkID       string  `json:"link_id"`
	Status       string  `json:"status"`
	CreatedVia   string  `json:"created_via"`
	BillingMode  string  `json:"billing_mode"`
	BillingFrom  *string `json:"billing_from"`
	BillingUntil *string `json:"billing_until"`
	AcceptedAt   *string `json:"accepted_at"`
	EndedAt      *string `json:"ended_at"`
	// PartnerHeld: the partner created the organization and its customer has
	// not taken it over; false from an API that does not know the field.
	PartnerHeld bool `json:"partner_held"`
}

// PartnerCustomer is a link as its partner sees it. No amounts.
type PartnerCustomer struct {
	PartnerLink `yaml:",inline"`

	CustomerOrgID string `json:"customer_org_id"`
	CustomerName  string `json:"customer_name"`
}

// OrganizationPartner is a customer's open link and how to reach the partner.
type OrganizationPartner struct {
	PartnerLink `yaml:",inline"`

	PartnerOrgID string  `json:"partner_org_id"`
	PartnerName  string  `json:"partner_name"`
	ContactPhone *string `json:"contact_phone"`
	ContactEmail *string `json:"contact_email"`
	ContactURL   *string `json:"contact_url"`
}

// PartnerTechnician is a member of a customer organization's partner group.
type PartnerTechnician struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

// DiscountRate is one rate of a partner's schedule.
type DiscountRate struct {
	ValidFrom       string  `json:"valid_from"`
	DiscountPercent float64 `json:"discount_percent"`
}

func partnerPath(orgID string) string { return "/partners/" + url.PathEscape(orgID) }

func orgPartnerPath(orgID string) string {
	return "/organizations/" + url.PathEscape(orgID) + "/partner"
}

// ── Partner side ──

// SetPartnerLogo uploads a PNG or JPEG (standard Base64); the profile it answers
// with names the SHA-256 of the PNG the portal stored.
func (c *Client) SetPartnerLogo(ctx context.Context, orgID, contentBase64 string) (*PartnerProfile, error) {
	var out struct {
		Profile *PartnerProfile `json:"profile"`
	}

	in := map[string]any{"content_base64": contentBase64, "rights_confirmed": true}
	if err := c.do(ctx, http.MethodPut, partnerPath(orgID)+"/profile/logo", in, &out); err != nil {
		return nil, err
	}

	return out.Profile, nil
}

// RemovePartnerLogo removes the logo; removed is false when there was none.
func (c *Client) RemovePartnerLogo(ctx context.Context, orgID string) (bool, error) {
	var out struct {
		Removed bool `json:"removed"`
	}
	if err := c.do(ctx, http.MethodDelete, partnerPath(orgID)+"/profile/logo", nil, &out); err != nil {
		return false, err
	}

	return out.Removed, nil
}

func (c *Client) GetPartnerConditions(ctx context.Context, orgID string) (*PartnerConditions, error) {
	var out struct {
		Conditions *PartnerConditions `json:"conditions"`
	}
	if err := c.do(ctx, http.MethodGet, partnerPath(orgID)+"/conditions", nil, &out); err != nil {
		return nil, err
	}

	return out.Conditions, nil
}

func (c *Client) GetPartnerAlerts(ctx context.Context, orgID string) (*PartnerAlerts, error) {
	var out struct {
		Alerts *PartnerAlerts `json:"alerts"`
	}
	if err := c.do(ctx, http.MethodGet, partnerPath(orgID)+"/alerts", nil, &out); err != nil {
		return nil, err
	}

	return out.Alerts, nil
}

// UpdatePartnerAlerts replaces both targets; the secret is non-empty only when
// this call made one (a new webhook URL, or rotate).
func (c *Client) UpdatePartnerAlerts(ctx context.Context, orgID string, emails []string, webhookURL *string, rotate bool) (*PartnerAlerts, string, error) {
	var out struct {
		Alerts *PartnerAlerts `json:"alerts"`
		Secret string         `json:"webhook_secret"`
	}

	if emails == nil {
		emails = []string{}
	}

	in := map[string]any{"emails": emails, "webhook_url": webhookURL, "rotate_secret": rotate}
	if err := c.do(ctx, http.MethodPut, partnerPath(orgID)+"/alerts", in, &out); err != nil {
		return nil, "", err
	}

	return out.Alerts, out.Secret, nil
}

// CreateInstallCode makes an installation code for a project; the code is only
// in this answer.
func (c *Client) CreateInstallCode(ctx context.Context, projectID string, in map[string]any) (*InstallCode, error) {
	var out struct {
		InstallCode *InstallCode `json:"install_code"`
	}
	if err := c.do(ctx, http.MethodPost, "/projects/"+url.PathEscape(projectID)+"/install-codes", in, &out); err != nil {
		return nil, err
	}

	return out.InstallCode, nil
}

// ListInstallCodes lists a project's installation codes, without the codes.
func (c *Client) ListInstallCodes(ctx context.Context, projectID string) ([]InstallCodeInfo, error) {
	var out struct {
		InstallCodes []InstallCodeInfo `json:"install_codes"`
	}
	if err := c.do(ctx, http.MethodGet, "/projects/"+url.PathEscape(projectID)+"/install-codes", nil, &out); err != nil {
		return nil, err
	}

	return out.InstallCodes, nil
}

func installCodePath(projectID, codeID string) string {
	return "/projects/" + url.PathEscape(projectID) + "/install-codes/" + url.PathEscape(codeID)
}

func (c *Client) GetInstallCode(ctx context.Context, projectID, codeID string) (*InstallCodeInfo, error) {
	var out struct {
		InstallCode *InstallCodeInfo `json:"install_code"`
	}
	if err := c.do(ctx, http.MethodGet, installCodePath(projectID, codeID), nil, &out); err != nil {
		return nil, err
	}

	return out.InstallCode, nil
}

// RevokeInstallCode revokes an open code; false for one that was redeemed,
// revoked or expired already.
func (c *Client) RevokeInstallCode(ctx context.Context, projectID, codeID string) (bool, error) {
	var out struct {
		Revoked bool `json:"revoked"`
	}

	err := c.do(ctx, http.MethodDelete, installCodePath(projectID, codeID), nil, &out)

	return out.Revoked, err
}

func (c *Client) GetPartnerProfile(ctx context.Context, orgID string) (*PartnerProfile, error) {
	var out struct {
		Profile *PartnerProfile `json:"profile"`
	}
	if err := c.do(ctx, http.MethodGet, partnerPath(orgID)+"/profile", nil, &out); err != nil {
		return nil, err
	}

	return out.Profile, nil
}

// UpdatePartnerProfile changes the fields in `in`; a contact field set to nil
// is cleared, a field left out stays.
func (c *Client) UpdatePartnerProfile(ctx context.Context, orgID string, in map[string]any) (*PartnerProfile, error) {
	var out struct {
		Profile *PartnerProfile `json:"profile"`
	}
	if err := c.do(ctx, http.MethodPatch, partnerPath(orgID)+"/profile", in, &out); err != nil {
		return nil, err
	}

	return out.Profile, nil
}

// ListPartnerInvitations returns the partner's latest 200 invitations.
func (c *Client) ListPartnerInvitations(ctx context.Context, orgID string) ([]PartnerInvitation, error) {
	var out struct {
		Invitations []PartnerInvitation `json:"invitations"`
	}
	if err := c.do(ctx, http.MethodGet, partnerPath(orgID)+"/invitations", nil, &out); err != nil {
		return nil, err
	}

	return out.Invitations, nil
}

func (c *Client) GetPartnerInvitation(ctx context.Context, orgID, invitationID string) (*PartnerInvitation, error) {
	var out struct {
		Invitation *PartnerInvitation `json:"invitation"`
	}
	if err := c.do(ctx, http.MethodGet, partnerPath(orgID)+"/invitations/"+url.PathEscape(invitationID), nil, &out); err != nil {
		return nil, err
	}

	return out.Invitation, nil
}

// CreatePartnerInvitation creates an invitation link; the answer is the only
// one with the code and the link.
func (c *Client) CreatePartnerInvitation(ctx context.Context, orgID string, in map[string]any) (*PartnerInvitation, error) {
	var out struct {
		Invitation *PartnerInvitation `json:"invitation"`
	}
	if err := c.do(ctx, http.MethodPost, partnerPath(orgID)+"/invitations", in, &out); err != nil {
		return nil, err
	}

	return out.Invitation, nil
}

// RevokePartnerInvitation revokes an open invitation; revoked is false for one
// that was no longer open (redeemed, expired or revoked before).
func (c *Client) RevokePartnerInvitation(ctx context.Context, orgID, invitationID string) (bool, error) {
	var out struct {
		Revoked bool `json:"revoked"`
	}

	err := c.do(ctx, http.MethodDelete, partnerPath(orgID)+"/invitations/"+url.PathEscape(invitationID), nil, &out)

	return out.Revoked, err
}

// ListPartnerCustomers returns every link of the partner, ended ones included.
func (c *Client) ListPartnerCustomers(ctx context.Context, orgID string) ([]PartnerCustomer, error) {
	var out struct {
		Customers []PartnerCustomer `json:"customers"`
	}
	if err := c.do(ctx, http.MethodGet, partnerPath(orgID)+"/customers", nil, &out); err != nil {
		return nil, err
	}

	return out.Customers, nil
}

// CreatePartnerCustomer opens a customer organization linked to the partner
// (the portal's "Kunden-Organization eröffnen").
func (c *Client) CreatePartnerCustomer(ctx context.Context, orgID string, in map[string]any) (*PartnerCustomer, error) {
	var out struct {
		Customer *PartnerCustomer `json:"customer"`
	}
	if err := c.do(ctx, http.MethodPost, partnerPath(orgID)+"/customers", in, &out); err != nil {
		return nil, err
	}

	return out.Customer, nil
}

// EndPartnerCustomer ends the partner's open link to the customer; without one
// the API answers 404. The customer organization stays.
func (c *Client) EndPartnerCustomer(ctx context.Context, orgID, customerOrgID string) error {
	return c.do(ctx, http.MethodDelete, partnerPath(orgID)+"/customers/"+url.PathEscape(customerOrgID), nil, nil)
}

// ── Customer side ──

// GetOrganizationPartner returns the organization's open link, nil without one.
func (c *Client) GetOrganizationPartner(ctx context.Context, orgID string) (*OrganizationPartner, error) {
	var out struct {
		Partner *OrganizationPartner `json:"partner"`
	}
	if err := c.do(ctx, http.MethodGet, orgPartnerPath(orgID), nil, &out); err != nil {
		return nil, err
	}

	return out.Partner, nil
}

// AcceptPartnerInvitation links the organization to the partner whose
// invitation code it is (organization owners only).
func (c *Client) AcceptPartnerInvitation(ctx context.Context, orgID, code string) (*OrganizationPartner, error) {
	var out struct {
		Partner *OrganizationPartner `json:"partner"`
	}
	if err := c.do(ctx, http.MethodPost, orgPartnerPath(orgID)+"/accept", map[string]any{"code": code}, &out); err != nil {
		return nil, err
	}

	return out.Partner, nil
}

// EndOrganizationPartner ends the organization's open link (owners only); 404
// without one.
func (c *Client) EndOrganizationPartner(ctx context.Context, orgID string) error {
	return c.do(ctx, http.MethodDelete, orgPartnerPath(orgID), nil, nil)
}

func (c *Client) ListPartnerTechnicians(ctx context.Context, orgID string) ([]PartnerTechnician, error) {
	var out struct {
		Members []PartnerTechnician `json:"members"`
	}
	if err := c.do(ctx, http.MethodGet, orgPartnerPath(orgID)+"/members", nil, &out); err != nil {
		return nil, err
	}

	return out.Members, nil
}

// AddPartnerTechnician puts a member of the partner organization into the
// customer's partner group.
func (c *Client) AddPartnerTechnician(ctx context.Context, orgID, email string) (*PartnerTechnician, error) {
	var out struct {
		Member *PartnerTechnician `json:"member"`
	}
	if err := c.do(ctx, http.MethodPost, orgPartnerPath(orgID)+"/members", map[string]any{"email": email}, &out); err != nil {
		return nil, err
	}

	return out.Member, nil
}

// RemovePartnerTechnician takes the user out of the partner group and out of
// the organization's permission groups; 404 when they were not in it.
func (c *Client) RemovePartnerTechnician(ctx context.Context, orgID string, userID int64) error {
	return c.do(ctx, http.MethodDelete, orgPartnerPath(orgID)+"/members/"+strconv.FormatInt(userID, 10), nil, nil)
}
