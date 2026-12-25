package sdk

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// PartnerAlertTestDelivery is one delivery a test alert queued.
type PartnerAlertTestDelivery struct {
	ID      string `json:"id"`
	Channel string `json:"channel"`
	Event   string `json:"event"`
	Status  string `json:"status"`
}

// PartnerAlertDelivery is one delivery of a partner alert to one target. A
// test alert has no customer, project or kind.
type PartnerAlertDelivery struct {
	ID           string  `json:"id"`
	Event        string  `json:"event"`
	Channel      string  `json:"channel"`
	Status       string  `json:"status"`
	Attempts     int64   `json:"attempts"`
	LastError    *string `json:"last_error"`
	CreatedAt    string  `json:"created_at"`
	SentAt       *string `json:"sent_at"`
	CustomerName *string `json:"customer_name"`
	ProjectName  *string `json:"project_name"`
	Kind         *string `json:"kind"`
}

// PartnerDocument is a document of the partner program the caller may
// download; the PDF is built anew on every download.
type PartnerDocument struct {
	Kind            string  `json:"kind"`
	TemplateVersion string  `json:"template_version"`
	Draft           bool    `json:"draft"`
	Variant         *string `json:"variant,omitempty"`
	Periods         []int64 `json:"periods,omitempty"`
}

// PartnerDocumentCustomer is an active customer and the documents about it.
type PartnerDocumentCustomer struct {
	CustomerOrgID string            `json:"customer_org_id"`
	CustomerName  string            `json:"customer_name"`
	CreatedVia    string            `json:"created_via"`
	Documents     []PartnerDocument `json:"documents"`
}

// PartnerDocuments is what listPartnerDocuments answers.
type PartnerDocuments struct {
	Available bool                      `json:"available"`
	Documents []PartnerDocument         `json:"documents"`
	Customers []PartnerDocumentCustomer `json:"customers"`
}

// TestPartnerAlerts sends a test alert to the configured targets.
func (c *Client) TestPartnerAlerts(ctx context.Context, orgID string) ([]PartnerAlertTestDelivery, error) {
	var out struct {
		Deliveries []PartnerAlertTestDelivery `json:"deliveries"`
	}
	if err := c.do(ctx, http.MethodPost, partnerPath(orgID)+"/alerts/test", nil, &out); err != nil {
		return nil, err
	}

	return out.Deliveries, nil
}

// ListPartnerAlertDeliveries lists the newest deliveries; limit 0 means the
// API's default (20).
func (c *Client) ListPartnerAlertDeliveries(ctx context.Context, orgID string, limit int) ([]PartnerAlertDelivery, error) {
	path := partnerPath(orgID) + "/alerts/deliveries"
	if limit > 0 {
		path += "?limit=" + strconv.Itoa(limit)
	}

	var out struct {
		Deliveries []PartnerAlertDelivery `json:"deliveries"`
	}
	if err := c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}

	return out.Deliveries, nil
}

// ListPartnerDocuments lists the documents the caller may download.
func (c *Client) ListPartnerDocuments(ctx context.Context, orgID string) (*PartnerDocuments, error) {
	var out PartnerDocuments
	if err := c.do(ctx, http.MethodGet, partnerPath(orgID)+"/documents", nil, &out); err != nil {
		return nil, err
	}

	return &out, nil
}

// GetPartnerDocument builds one document as a PDF. customerOrgID is required
// for every kind but partner_contract and avv_partner; days (30, 90 or 365) is
// only used by backup_evidence, 0 means the API's default.
func (c *Client) GetPartnerDocument(ctx context.Context, orgID, kind, customerOrgID string, days int) (*Download, error) {
	q := url.Values{}
	if customerOrgID != "" {
		q.Set("customer_org_id", customerOrgID)
	}

	if days > 0 {
		q.Set("days", strconv.Itoa(days))
	}

	return c.download(ctx, partnerPath(orgID)+"/documents/"+url.PathEscape(kind), q, nil)
}

// GetPartnerWizardPackage downloads the partner's Wizard package as a ZIP. With
// an installation code (and its project), the package installs with it; the
// code goes in a header so that it stays out of access logs.
func (c *Client) GetPartnerWizardPackage(ctx context.Context, orgID, operatingSystem, projectID, installCode string) (*Download, error) {
	q := url.Values{}
	if operatingSystem != "" {
		q.Set("os", operatingSystem)
	}

	if projectID != "" {
		q.Set("project_id", projectID)
	}

	var headers map[string]string
	if installCode != "" {
		headers = map[string]string{"X-Install-Code": installCode}
	}

	return c.download(ctx, partnerPath(orgID)+"/wizard-package", q, headers)
}
