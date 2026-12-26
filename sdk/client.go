// Package sdk is the Go client of the lionbackup public API
// (apps/bz/portal/openapi.yaml), shared by lionbackup-cli. It started as the
// Terraform provider's client (terraform-provider/internal/provider), which
// moves onto it in a later step; until then the two are kept in step by hand.
package sdk

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultAPIBase and DefaultTokenURL are production: the public API and the
// authentik token endpoint the service-account key is exchanged at. The vanity
// host authentik.lionbackup.cloud answers the token POST with a 301, which no
// client follows, hence the env-qualified one.
const (
	DefaultAPIBase  = "https://api.lionbackup.cloud/api/v1"
	DefaultTokenURL = "https://authentik.prod.lionbackup.cloud/application/o/token/" // #nosec G101 -- a URL, no credential
)

// Client talks to the lionbackup public API. It lazily exchanges the service
// account API key for a short-lived JWT at authentik and refreshes it before
// expiry, or uses a ready access token (WithAccessToken).
type Client struct {
	apiBase   string // https://api.<env>.lionbackup.cloud/api/v1
	tokenURL  string // https://authentik.<env>.lionbackup.cloud/application/o/token/
	apiKey    string
	userAgent string
	http      *http.Client

	// wait pauses between retries; tests replace it to record the delays
	// instead of sleeping through them.
	wait func(ctx context.Context, d time.Duration) error

	// zoneReadyTimeout bounds how long a token create waits for its zone to
	// confirm the token (zone_ready); 0 does not wait. Provider attribute
	// zone_ready_timeout.
	zoneReadyTimeout time.Duration

	// tokenCache, when set, keeps the exchanged JWT between two runs of a
	// short-lived program such as the CLI, so not every command pays a token
	// exchange (WithTokenCache).
	tokenCache TokenCache

	// retryNotice, when set, is told about every wait before a retry
	// (WithRetryNotice).
	retryNotice func(status int, wait time.Duration)

	mu       sync.Mutex
	jwt      string
	jwtUntil time.Time
	// refused is the token the API answered 401 to last; tokenCache may still
	// hold it.
	refused string
	// static marks a token handed in with WithAccessToken: it is never
	// exchanged or refreshed.
	static bool

	// maxResponse bounds a JSON answer (defaultMaxResponse); tests lower it.
	maxResponse int64
}

// defaultMaxResponse bounds a JSON answer. 4 MiB were too few: the project list
// of an organization with thousands of closed projects came to 566 KB gzipped
// and more than 4 MiB unpacked (dev e2e organization, December 2026).
const defaultMaxResponse = 64 << 20

// ErrResponseTooLarge: an answer was longer than the client reads. It is
// returned instead of decoding a cut-off body.
var ErrResponseTooLarge = errors.New("response too large")

// readBounded reads body up to limit bytes. A longer body is an error wrapping
// ErrResponseTooLarge, never a silently truncated read.
func readBounded(body io.Reader, limit int64, method, path string) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read %s %s: %w", method, path, err)
	}

	if int64(len(raw)) > limit {
		return nil, fmt.Errorf("%s %s: %w: more than %d MiB, not read", method, path, ErrResponseTooLarge, limit>>20)
	}

	return raw, nil
}

// TokenCache stores an exchanged access token outside the client.
type TokenCache interface {
	Load() (token string, until time.Time)
	Store(token string, until time.Time)
}

// Option configures a Client.
type Option func(*Client)

// WithAPIBase sets the API base URL (default DefaultAPIBase).
func WithAPIBase(u string) Option {
	return func(c *Client) {
		if u != "" {
			c.apiBase = strings.TrimRight(u, "/")
		}
	}
}

// WithTokenURL sets the token endpoint the API key is exchanged at (default
// DefaultTokenURL).
func WithTokenURL(u string) Option {
	return func(c *Client) {
		if u != "" {
			c.tokenURL = u
		}
	}
}

// WithAPIKey authenticates with a service-account API key from the portal.
func WithAPIKey(key string) Option { return func(c *Client) { c.apiKey = key } }

// WithAccessToken authenticates with a ready JWT instead of exchanging a key.
func WithAccessToken(token string) Option {
	return func(c *Client) {
		c.jwt = token
		c.static = true
	}
}

// WithUserAgent sets the User-Agent of every request.
func WithUserAgent(ua string) Option { return func(c *Client) { c.userAgent = ua } }

// WithHTTPClient replaces the HTTP client, e.g. with one whose transport logs
// requests.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h != nil {
			c.http = h
		}
	}
}

// WithTokenCache keeps exchanged tokens in cache.
func WithTokenCache(cache TokenCache) Option { return func(c *Client) { c.tokenCache = cache } }

// WithRetryNotice calls notice before every wait for a retry on 429 or 503, with
// the status the API answered. The waits add up to over a minute.
func WithRetryNotice(notice func(status int, wait time.Duration)) Option {
	return func(c *Client) { c.retryNotice = notice }
}

// WithZoneReadyTimeout bounds how long WaitZoneReady-style helpers wait by
// default.
func WithZoneReadyTimeout(d time.Duration) Option { return func(c *Client) { c.zoneReadyTimeout = d } }

// New builds a client from options.
func New(opts ...Option) *Client {
	c := &Client{
		apiBase:  DefaultAPIBase,
		tokenURL: DefaultTokenURL,
		http:     &http.Client{Timeout: 30 * time.Second},
		wait:     sleepCtx,

		maxResponse:      defaultMaxResponse,
		zoneReadyTimeout: defaultZoneReadyTimeout,
	}
	for _, o := range opts {
		o(c)
	}

	return c
}

// APIBase is the base URL the client talks to.
func (c *Client) APIBase() string { return c.apiBase }

// AccessToken returns a valid access token, exchanging the API key when needed.
func (c *Client) AccessToken(ctx context.Context) (string, error) { return c.token(ctx) }

// RenewAccessToken exchanges the API key again after the API answered 401 to
// refused. The other requests of the client do this by themselves.
func (c *Client) RenewAccessToken(ctx context.Context, refused string) (string, error) {
	if !c.forgetToken(refused) {
		return "", ErrNoCredentials
	}

	return c.token(ctx)
}

// APIError is a non-2xx answer with the API's machine-readable error code.
// ClientIP is the address the API saw where it names one (api_ip_not_allowed);
// Index points at the refused entry of an allowlist write.
type APIError struct {
	Status   int
	Code     string
	ClientIP string
	Index    *int
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("lionbackup API: HTTP %d (%s)", e.Status, e.Code)
	if e.Code == "api_ip_not_allowed" {
		// Every resource and data source reports this one the same way: the
		// run cannot fix it from here, only the portal can.
		from := "the address this request came from"
		if e.ClientIP != "" {
			from += ", " + e.ClientIP + ","
		}

		msg += ": the organization's API allowlist does not contain " + from + " so the API refuses " +
			"every request for this organization from there. An owner, admin or network member of the " +
			"organization can add the address in the portal under API allowlist; the portal itself is " +
			"not restricted by this list."
	}

	return msg
}

// IsNotFound reports whether err is the API's 404 (unknown resource or no role).
func IsNotFound(err error) bool {
	apiErr := &APIError{}
	ok := errors.As(err, &apiErr)
	return ok && apiErr.Status == http.StatusNotFound
}

// NewClient is the Terraform provider's constructor, kept so its tests and
// code move over unchanged.
func NewClient(apiBase, tokenURL, apiKey string) *Client {
	return New(WithAPIBase(apiBase), WithTokenURL(tokenURL), WithAPIKey(apiKey))
}

// ErrNoCredentials: the client has neither an API key nor an access token.
var ErrNoCredentials = errors.New("no credentials: neither an API key nor an access token is configured")

// ErrKeyRefused: the token endpoint answered that the API key is not valid. Any
// other failure of the exchange (network, server error) says nothing about it.
var ErrKeyRefused = errors.New("the API key was refused (revoked key? wrong environment?)")

// IsCode reports whether err is an API answer with this error code.
func IsCode(err error, code string) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Code == code
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// token returns a valid JWT, exchanging the API key when none is cached or the
// cached one is within a minute of expiry.
func (c *Client) token(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.static {
		return c.jwt, nil
	}

	if c.jwt != "" && time.Now().Before(c.jwtUntil.Add(-time.Minute)) {
		return c.jwt, nil
	}

	if c.tokenCache != nil {
		if tok, until := c.tokenCache.Load(); tok != "" && tok != c.refused && time.Now().Before(until.Add(-time.Minute)) {
			c.jwt, c.jwtUntil = tok, until
			return c.jwt, nil
		}
	}

	if c.apiKey == "" {
		return "", ErrNoCredentials
	}

	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {"lionbackup-api"},
		"client_secret": {c.apiKey},
		"scope":         {"profile lionbackup_api"},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("token exchange: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		// Deliberately WITHOUT the response body: authentik error pages must
		// not leak into logs alongside anything secret-adjacent.
		if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized {
			return "", fmt.Errorf("token exchange failed: HTTP %d: %w", resp.StatusCode, ErrKeyRefused)
		}

		return "", fmt.Errorf("token exchange failed: HTTP %d", resp.StatusCode)
	}

	var tok struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tok); err != nil || tok.AccessToken == "" {
		return "", fmt.Errorf("token exchange: unexpected response")
	}

	c.jwt = tok.AccessToken
	if tok.ExpiresIn <= 0 {
		tok.ExpiresIn = 300
	}

	c.jwtUntil = time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second)
	if c.tokenCache != nil {
		c.tokenCache.Store(c.jwt, c.jwtUntil)
	}

	return c.jwt, nil
}

// forgetToken makes the next request exchange the API key again. It reports false
// when there is no key to do that with.
func (c *Client) forgetToken(refused string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.static || c.apiKey == "" {
		return false
	}

	c.refused = refused
	if c.jwt == refused {
		c.jwt = ""
	}

	return true
}

// waitForRetry pauses before the next attempt at a request the API answered with
// a transient status.
func (c *Client) waitForRetry(ctx context.Context, resp *http.Response, attempt int) error {
	wait := retryAfter(resp.Header.Get("Retry-After"), attempt)
	if c.retryNotice != nil {
		c.retryNotice(resp.StatusCode, wait)
	}

	return c.wait(ctx, wait)
}

type finishRequestKey struct{}

// FinishRequest returns a context that, once canceled, ends the client's pauses
// and keeps it from sending another request, but lets the one under way finish.
// It is for a request whose answer comes only once, such as a token's secret.
func FinishRequest(ctx context.Context) context.Context {
	return context.WithValue(ctx, finishRequestKey{}, true)
}

// maxAttempts bounds the retries on 429 (rate limited) and 503 (API fail-closed
// while authentik is unreachable, or a deploy in progress). Both are transient
// by contract; the API's Retry-After says how long to wait. Five retries wait at
// least 2+4+8+16+32 = 62 s together, one whole budget window (60 s): the edge's
// per-IP budget slides and answers Retry-After 1 while the minute is full, and
// three quick retries were spent long before it had room again (a CI runner
// that shares its address with other jobs, 19.12.2026).
const maxAttempts = 6

// retryAfter turns a Retry-After header into a wait: the longer of the header
// and an exponential backoff (2s, 4s, 8s, 16s, 32s), so a short header cannot
// burn the retries within seconds, and a cap so a bogus value can never stall an
// apply for minutes.
func retryAfter(header string, attempt int) time.Duration {
	wait := 1 << attempt
	if secs, err := strconv.Atoi(strings.TrimSpace(header)); err == nil && secs > wait {
		wait = secs
	}

	if wait > 65 {
		wait = 65
	}

	return time.Duration(wait) * time.Second
}

// do performs one authenticated request. A non-2xx answer becomes an *APIError;
// out (when non-nil) receives the decoded JSON body. 429/503 are retried up to
// maxAttempts times, honoring Retry-After — a Terraform apply touching many
// resources must not fail on the per-service-account budget (60/min). A 401 is
// answered once with a new token: the cached one can be refused while the key is
// still valid.
func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	return c.doWithHeaders(ctx, method, path, nil, in, out)
}

// doWithHeaders is do with extra request headers (If-Match of an allowlist write).
func (c *Client) doWithHeaders(ctx context.Context, method, path string, headers map[string]string, in, out any) error {
	var payload []byte
	if in != nil {
		var err error
		if payload, err = json.Marshal(in); err != nil {
			return err
		}
	}

	var (
		resp    *http.Response
		raw     []byte
		renewed bool
	)
	for attempt := 1; ; attempt++ {
		jwt, err := c.token(ctx)
		if err != nil {
			return err
		}

		var body io.Reader
		if in != nil {
			body = bytes.NewReader(payload)
		}

		reqCtx := ctx

		if ctx.Value(finishRequestKey{}) != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}

			reqCtx = context.WithoutCancel(ctx)
		}

		req, err := http.NewRequestWithContext(reqCtx, method, c.apiBase+path, body)
		if err != nil {
			return err
		}

		req.Header.Set("Authorization", "Bearer "+jwt)
		req.Header.Set("Accept", "application/json")

		if c.userAgent != "" {
			req.Header.Set("User-Agent", c.userAgent)
		}

		if in != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		for k, v := range headers {
			req.Header.Set(k, v)
		}

		resp, err = c.http.Do(req)
		if err != nil {
			return err
		}

		raw, err = readBounded(resp.Body, c.maxResponse, method, path)
		_ = resp.Body.Close()

		if err != nil {
			return err
		}

		if resp.StatusCode == http.StatusUnauthorized && !renewed && c.forgetToken(jwt) {
			renewed = true
			continue
		}

		if (resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode != http.StatusServiceUnavailable) || attempt >= maxAttempts {
			break
		}

		if err := c.waitForRetry(ctx, resp, attempt); err != nil {
			return err
		}
	}

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		apiErr := &APIError{Status: resp.StatusCode, Code: "unknown"}

		var e struct {
			Error    string `json:"error"`
			ClientIP string `json:"client_ip"`
			Index    *int   `json:"index"`
		}
		if json.Unmarshal(raw, &e) == nil && e.Error != "" {
			apiErr.Code = e.Error
			apiErr.ClientIP = e.ClientIP
			apiErr.Index = e.Index
		}

		return apiErr
	}

	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("decode %s %s: %w", method, path, err)
		}
	}

	return nil
}

// ── API payloads (mirror apps/bz/portal/openapi.yaml) ──

type Project struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Status             string  `json:"status"`
	OrganizationID     string  `json:"organization_id"`
	AvailabilityZoneID string  `json:"availability_zone_id"`
	AlertEmail         *string `json:"alert_email"`
	BillingReference   *string `json:"billing_reference"`
	AnomalyDetection   bool    `json:"anomaly_detection"`
	// The detector's phase (off, learning, monitored, paused, ended); nil until
	// it has recorded the project, within about five minutes.
	AnomalyPhase     *string           `json:"anomaly_phase"`
	ImmutableStorage bool              `json:"immutable_storage"`
	RetentionDays    *int64            `json:"retention_days"`
	BackupAllowlist  *AllowlistSummary `json:"backup_allowlist,omitempty"`
	CreatedAt        string            `json:"created_at"`
}

type Zone struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Status       string `json:"status"`
	Provider     string `json:"provider"`
	LocationCity string `json:"location_city"`
	StorageType  string `json:"storage_type"`
}

// AllowlistSummary is an allowlist in brief, as organizations and projects
// carry it; the networks themselves are on the allowlist's own operation.
type AllowlistSummary struct {
	Enforced bool  `json:"enforced"`
	Count    int64 `json:"count"`
}

type Organization struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Status        string            `json:"status"`
	Role          string            `json:"role"`
	PaymentMethod string            `json:"payment_method"`          // transfer | sepa_debit; absent for a pure member
	APIAllowlist  *AllowlistSummary `json:"api_allowlist,omitempty"` // absent for member and partner
}

// SepaMandate is the mandate block of getOrganization. The API masks the IBAN
// and never sends the BIC; both stay that way here — a Terraform state is no
// place for bank details either.
type SepaMandate struct {
	Status        string  `json:"status"` // active | revoked
	Reference     string  `json:"reference"`
	IbanMasked    string  `json:"iban_masked"`
	AccountHolder string  `json:"account_holder"`
	GrantedAt     *string `json:"granted_at"`
	RevokedAt     *string `json:"revoked_at"`
}

// OrganizationDetail is the single read: the list item plus the mandate, nil
// while the organization never granted one.
type OrganizationDetail struct {
	Organization `yaml:",inline"`

	SepaMandate *SepaMandate `json:"sepa_mandate"`
}

// Whoami is the acting identity: service account, owning user and the owner's
// effective org roles (org id → role), exactly what the portal UI resolves.
// ClientIP is the address the API saw (API 1.7.0-alpha; empty before).
type Whoami struct {
	ServiceAccount string            `json:"service_account"`
	OwnerID        string            `json:"owner_id"`
	OwnerEmail     string            `json:"owner_email"`
	Organizations  map[string]string `json:"organizations"`
	ClientIP       string            `json:"client_ip"`
}

type TokenMeta struct {
	ID              string  `json:"id"`
	Type            string  `json:"type"`
	OperatingSystem string  `json:"operating_system"`
	IsActive        bool    `json:"is_active"`
	CreatedAt       string  `json:"created_at"`
	UsageCount      int64   `json:"usage_count"`
	UsageCountLimit *int64  `json:"usage_count_limit"`
	Expire          *string `json:"expire"`
	PartnerOrgID    *string `json:"partner_org_id"`
	// PartnerAccessEndedAt is set once the partner whose technician made the
	// token lost access to the organization.
	PartnerAccessEndedAt *string `json:"partner_access_ended_at"`
	// ZoneReady: true once the token's zone has confirmed it, false while it has
	// not, nil when the zone does not confirm tokens (API 1.4.0-alpha; absent
	// before, which decodes as nil too).
	ZoneReady *bool `json:"zone_ready"`
}

func (c *Client) Zones(ctx context.Context) ([]Zone, error) {
	var out struct {
		Zones []Zone `json:"zones"`
	}
	if err := c.do(ctx, http.MethodGet, "/zones", nil, &out); err != nil {
		return nil, err
	}

	return out.Zones, nil
}

func (c *Client) Organizations(ctx context.Context) ([]Organization, error) {
	var out struct {
		Organizations []Organization `json:"organizations"`
	}
	if err := c.do(ctx, http.MethodGet, "/organizations", nil, &out); err != nil {
		return nil, err
	}

	return out.Organizations, nil
}

// GetOrganization reads one organization with its payment method and mandate
// state; an organization the owner has no role in answers 404.
func (c *Client) GetOrganization(ctx context.Context, id string) (*OrganizationDetail, error) {
	var out struct {
		Organization *OrganizationDetail `json:"organization"`
	}
	if err := c.do(ctx, http.MethodGet, "/organizations/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}

	return out.Organization, nil
}

func (c *Client) Whoami(ctx context.Context) (*Whoami, error) {
	var out Whoami
	if err := c.do(ctx, http.MethodGet, "/whoami", nil, &out); err != nil {
		return nil, err
	}

	return &out, nil
}

// ListProjects returns the projects of one organization; an organization the
// owner has no role in answers 404 (the API does not leak existence).
func (c *Client) ListProjects(ctx context.Context, orgID string) ([]Project, error) {
	var out struct {
		Projects []Project `json:"projects"`
	}
	if err := c.do(ctx, http.MethodGet, "/organizations/"+url.PathEscape(orgID)+"/projects", nil, &out); err != nil {
		return nil, err
	}

	return out.Projects, nil
}

func (c *Client) GetProject(ctx context.Context, id string) (*Project, error) {
	var out struct {
		Project *Project `json:"project"`
	}
	if err := c.do(ctx, http.MethodGet, "/projects/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}

	return out.Project, nil
}

func (c *Client) CreateProject(ctx context.Context, orgID string, in map[string]any) (*Project, error) {
	var out struct {
		Project *Project `json:"project"`
	}

	err := c.do(ctx, http.MethodPost, "/organizations/"+url.PathEscape(orgID)+"/projects", in, &out)
	if err != nil {
		return nil, err
	}

	return out.Project, nil
}

func (c *Client) UpdateProject(ctx context.Context, id string, in map[string]any) (*Project, error) {
	var out struct {
		Project *Project `json:"project"`
	}
	if err := c.do(ctx, http.MethodPatch, "/projects/"+url.PathEscape(id), in, &out); err != nil {
		return nil, err
	}

	return out.Project, nil
}

// CloseProject closes the project and returns it in its new state.
func (c *Client) CloseProject(ctx context.Context, id string) (*Project, error) {
	var out struct {
		Project *Project `json:"project"`
	}
	if err := c.do(ctx, http.MethodPost, "/projects/"+url.PathEscape(id)+"/close", nil, &out); err != nil {
		return nil, err
	}

	return out.Project, nil
}

func (c *Client) ListTokens(ctx context.Context, projectID string) ([]TokenMeta, error) {
	var out struct {
		Tokens []TokenMeta `json:"tokens"`
	}
	if err := c.do(ctx, http.MethodGet, "/projects/"+url.PathEscape(projectID)+"/tokens", nil, &out); err != nil {
		return nil, err
	}

	return out.Tokens, nil
}

type CreatedToken struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	Secret    string `json:"secret"`
	ZoneReady *bool  `json:"zone_ready"`
}

func (c *Client) CreateToken(ctx context.Context, projectID string, in map[string]any) (*CreatedToken, error) {
	var out struct {
		Token *CreatedToken `json:"token"`
	}

	err := c.do(ctx, http.MethodPost, "/projects/"+url.PathEscape(projectID)+"/tokens", in, &out)
	if err != nil {
		return nil, err
	}

	return out.Token, nil
}

// defaultZoneReadyTimeout is how long a token create waits for its zone when the
// provider configuration does not say otherwise.
const defaultZoneReadyTimeout = 60 * time.Second

// ErrZoneSyncTimeout: the token exists, but its zone has not confirmed it within
// the timeout, so a backup with it would still be refused (401).
var ErrZoneSyncTimeout = errors.New("zone_sync_timeout")

// zoneReadyPauses are the gaps between two looks at zone_ready; the last one
// repeats. A typical confirmation takes well under a second, and even a full
// minute stays far below the API budget of 60 requests per minute.
var zoneReadyPauses = []time.Duration{250 * time.Millisecond, 500 * time.Millisecond, time.Second, 2 * time.Second}

// WaitZoneReady polls the project's token list until the token reports
// zone_ready true, or null (its zone does not confirm tokens, nothing to wait
// for). The timeout bounds the whole wait, requests included; it returns how long
// it took. A token missing from the list is an error, not a wait.
func (c *Client) WaitZoneReady(ctx context.Context, projectID, tokenID string, timeout time.Duration) (time.Duration, error) {
	start := time.Now()

	err := c.waitForZone(ctx, timeout, func(ctx context.Context) (bool, error) {
		tokens, err := c.ListTokens(ctx, projectID)
		if err != nil {
			return false, err
		}

		for i := range tokens {
			if tokens[i].ID == tokenID {
				return tokens[i].ZoneReady == nil || *tokens[i].ZoneReady, nil
			}
		}

		return false, fmt.Errorf("token %s is missing from the token list of project %s", tokenID, projectID)
	})
	if errors.Is(err, ErrZoneSyncTimeout) {
		err = fmt.Errorf("%w: the zone has not confirmed token %s after %s", err, tokenID, timeout)
	}

	return time.Since(start), err
}

// waitForZone calls ready until it reports true or an error, with the pauses of
// zoneReadyPauses. When the timeout ends it, also in the middle of a request or of
// the client's own retries, the error is ErrZoneSyncTimeout.
func (c *Client) waitForZone(ctx context.Context, timeout time.Duration, ready func(context.Context) (bool, error)) error {
	limited, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	for i := 0; ; i++ {
		done, err := ready(limited)
		if err == nil && done {
			return nil
		}

		if err == nil {
			err = c.wait(limited, zoneReadyPauses[min(i, len(zoneReadyPauses)-1)])
		}

		if err != nil {
			if limited.Err() != nil && ctx.Err() == nil {
				return ErrZoneSyncTimeout
			}

			return err
		}
	}
}

func (c *Client) DeleteToken(ctx context.Context, projectID, tokenID string) error {
	return c.do(ctx, http.MethodDelete,
		"/projects/"+url.PathEscape(projectID)+"/tokens/"+url.PathEscape(tokenID), nil, nil)
}
