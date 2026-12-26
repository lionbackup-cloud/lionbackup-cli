package sdk

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fakeAPI is authentik's token endpoint and the public API in one httptest
// server. Handlers are swapped per test; the token endpoint records every
// exchange so caching and refresh can be asserted.
type fakeAPI struct {
	t              *testing.T
	srv            *httptest.Server
	tokenCalls     atomic.Int32
	expiresIn      int
	tokenStatus    int
	lastTokenForm  map[string]string
	lastAuthHeader atomic.Pointer[string]
	api            http.HandlerFunc
}

func newFakeAPI(t *testing.T) *fakeAPI {
	t.Helper()
	f := &fakeAPI{t: t, expiresIn: 900, tokenStatus: http.StatusOK}
	mux := http.NewServeMux()
	mux.HandleFunc("/application/o/token/", func(w http.ResponseWriter, r *http.Request) {
		f.tokenCalls.Add(1)

		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseForm(); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		f.lastTokenForm = map[string]string{}
		for k := range r.PostForm {
			f.lastTokenForm[k] = r.PostForm.Get(k)
		}

		if f.tokenStatus != http.StatusOK {
			w.WriteHeader(f.tokenStatus)
			_, _ = w.Write([]byte(`{"error":"invalid_client"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "jwt-" + time.Now().Format(time.RFC3339Nano),
			"token_type":   "Bearer",
			"expires_in":   f.expiresIn,
		})
	})
	mux.HandleFunc("/api/v1/", func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		f.lastAuthHeader.Store(&auth)

		if f.api == nil {
			w.WriteHeader(http.StatusNotImplemented)
			return
		}

		f.api(w, r)
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)

	return f
}

// client returns a Client against the fake with retry sleeps recorded instead
// of slept.
func (f *fakeAPI) client(waits *[]time.Duration) *Client {
	c := NewClient(f.srv.URL+"/api/v1/", f.srv.URL+"/application/o/token/", "key-123")
	c.wait = func(_ context.Context, d time.Duration) error {
		*waits = append(*waits, d)
		return nil
	}

	return c
}

func jsonAPI(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func TestTokenExchangeSendsClientCredentialsForm(t *testing.T) {
	f := newFakeAPI(t)
	f.api = jsonAPI(http.StatusOK, `{"zones":[]}`)

	var waits []time.Duration

	c := f.client(&waits)

	if _, err := c.Zones(context.Background()); err != nil {
		t.Fatalf("Zones: %v", err)
	}
	// The form is the contract with authentik (tests/api/curl/lib.sh api_login).
	want := map[string]string{
		"grant_type":    "client_credentials",
		"client_id":     "lionbackup-api",
		"client_secret": "key-123",
		"scope":         "profile lionbackup_api",
	}
	for k, v := range want {
		if got := f.lastTokenForm[k]; got != v {
			t.Errorf("form %s = %q, want %q", k, got, v)
		}
	}

	if len(f.lastTokenForm) != len(want) {
		t.Errorf("unexpected form fields: %v", f.lastTokenForm)
	}

	if got := *f.lastAuthHeader.Load(); !strings.HasPrefix(got, "Bearer jwt-") {
		t.Errorf("Authorization = %q, want Bearer jwt-…", got)
	}
}

func TestTokenIsCachedAcrossRequests(t *testing.T) {
	f := newFakeAPI(t)
	f.api = jsonAPI(http.StatusOK, `{"zones":[]}`)

	var waits []time.Duration

	c := f.client(&waits)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		if _, err := c.Zones(ctx); err != nil {
			t.Fatalf("Zones #%d: %v", i, err)
		}
	}

	if n := f.tokenCalls.Load(); n != 1 {
		t.Errorf("token exchanges = %d, want 1 (JWT must be cached)", n)
	}
}

func TestTokenIsRefreshedBeforeExpiry(t *testing.T) {
	f := newFakeAPI(t)
	f.api = jsonAPI(http.StatusOK, `{"zones":[]}`)
	// 30 s lifetime is inside the one-minute safety margin, so the second
	// request must exchange again instead of presenting a JWT about to expire.
	f.expiresIn = 30

	var waits []time.Duration

	c := f.client(&waits)
	ctx := context.Background()

	if _, err := c.Zones(ctx); err != nil {
		t.Fatal(err)
	}

	if _, err := c.Zones(ctx); err != nil {
		t.Fatal(err)
	}

	if n := f.tokenCalls.Load(); n != 2 {
		t.Errorf("token exchanges = %d, want 2 (refresh within the expiry margin)", n)
	}
}

func TestTokenExchangeFailureDoesNotLeakBody(t *testing.T) {
	f := newFakeAPI(t)
	f.tokenStatus = http.StatusUnauthorized

	var waits []time.Duration

	c := f.client(&waits)

	_, err := c.Zones(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "HTTP 401") {
		t.Errorf("error %q should name the status", err)
	}

	if strings.Contains(err.Error(), "invalid_client") {
		t.Errorf("error %q must not echo the authentik response body", err)
	}

	if _, ok := errors.AsType[*APIError](err); ok {
		t.Error("a token exchange failure is not an APIError (no API code involved)")
	}
}

func TestRetryOn429HonoursRetryAfterWithCap(t *testing.T) {
	f := newFakeAPI(t)

	var calls atomic.Int32

	f.api = func(w http.ResponseWriter, _ *http.Request) {
		n := calls.Add(1)

		w.Header().Set("Content-Type", "application/json")

		switch n {
		case 1:
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate_limited"}`))
		case 2:
			w.Header().Set("Retry-After", "3600") // bogus: must be capped
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate_limited"}`))
		default:
			_, _ = w.Write([]byte(`{"zones":[{"id":"z1","name":"de01-1"}]}`))
		}
	}

	var waits []time.Duration

	c := f.client(&waits)

	zones, err := c.Zones(context.Background())
	if err != nil {
		t.Fatalf("Zones: %v", err)
	}

	if len(zones) != 1 || zones[0].Name != "de01-1" {
		t.Errorf("zones = %+v", zones)
	}

	if calls.Load() != 3 {
		t.Errorf("API calls = %d, want 3", calls.Load())
	}

	wantWaits := []time.Duration{7 * time.Second, 65 * time.Second}
	if len(waits) != len(wantWaits) {
		t.Fatalf("waits = %v, want %v", waits, wantWaits)
	}

	for i := range wantWaits {
		if waits[i] != wantWaits[i] {
			t.Errorf("wait #%d = %v, want %v", i, waits[i], wantWaits[i])
		}
	}
}

// The edge's per-IP budget slides: while the minute is full it answers
// Retry-After 1. The backoff, not the header, must then set the pace, or the
// retries are gone long before the window has room again.
func TestRetryOnShortRetryAfterBacksOff(t *testing.T) {
	f := newFakeAPI(t)

	var calls atomic.Int32

	f.api = func(w http.ResponseWriter, _ *http.Request) {
		n := calls.Add(1)

		w.Header().Set("Content-Type", "application/json")

		if n <= 4 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate_limited"}`))
			return
		}

		_, _ = w.Write([]byte(`{"zones":[{"id":"z1","name":"de01-1"}]}`))
	}

	var waits []time.Duration

	c := f.client(&waits)

	if _, err := c.Zones(context.Background()); err != nil {
		t.Fatalf("Zones: %v", err)
	}

	if calls.Load() != 5 {
		t.Errorf("API calls = %d, want 5", calls.Load())
	}

	wantWaits := []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second}
	if len(waits) != len(wantWaits) {
		t.Fatalf("waits = %v, want %v", waits, wantWaits)
	}

	for i := range wantWaits {
		if waits[i] != wantWaits[i] {
			t.Errorf("wait #%d = %v, want %v", i, waits[i], wantWaits[i])
		}
	}
}

func TestRetryGivesUpAfterAFullWindow(t *testing.T) {
	f := newFakeAPI(t)

	var calls atomic.Int32

	f.api = func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable) // no Retry-After: backoff
		_, _ = w.Write([]byte(`{"error":"service_unavailable"}`))
	}

	var waits []time.Duration

	c := f.client(&waits)

	_, err := c.Zones(context.Background())

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *APIError", err)
	}

	if apiErr.Status != http.StatusServiceUnavailable || apiErr.Code != "service_unavailable" {
		t.Errorf("apiErr = %+v", apiErr)
	}

	if calls.Load() != maxAttempts {
		t.Errorf("API calls = %d, want %d (one try + five retries)", calls.Load(), maxAttempts)
	}
	// 62 s of waiting together: more than one 60 s budget window.
	wantWaits := []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 32 * time.Second}
	if len(waits) != len(wantWaits) {
		t.Fatalf("waits = %v, want %v", waits, wantWaits)
	}

	for i := range wantWaits {
		if waits[i] != wantWaits[i] {
			t.Errorf("wait #%d = %v, want %v", i, waits[i], wantWaits[i])
		}
	}
}

func TestRetryStopsWhenContextIsCancelled(t *testing.T) {
	f := newFakeAPI(t)
	f.api = func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
	}
	c := NewClient(f.srv.URL+"/api/v1", f.srv.URL+"/application/o/token/", "key")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := c.Zones(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled (real sleep must respect ctx)", err)
	}
}

func TestNon2xxBecomesAPIErrorWithCode(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		code   string
	}{
		{"401 invalid_token", http.StatusUnauthorized, `{"error":"invalid_token"}`, "invalid_token"},
		{"403 permission_denied", http.StatusForbidden, `{"error":"permission_denied"}`, "permission_denied"},
		{"409 project_closed", http.StatusConflict, `{"error":"project_closed"}`, "project_closed"},
		{"422 invalid_zone", http.StatusUnprocessableEntity, `{"error":"invalid_zone"}`, "invalid_zone"},
		{"502 without json body", http.StatusBadGateway, `<html>edge</html>`, "unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFakeAPI(t)
			f.api = jsonAPI(tc.status, tc.body)

			var waits []time.Duration

			c := f.client(&waits)

			_, err := c.GetProject(context.Background(), "p1")

			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v, want *APIError", err)
			}

			if apiErr.Status != tc.status || apiErr.Code != tc.code {
				t.Errorf("got %+v, want status %d code %s", apiErr, tc.status, tc.code)
			}

			if len(waits) != 0 {
				t.Errorf("no retry expected for %d, got waits %v", tc.status, waits)
			}
		})
	}
}

// projectListOfSize is a project list answer of at least n bytes.
func projectListOfSize(n int) (body string, count int) {
	const item = `{"id":"00000000-0000-0000-0000-000000000000","name":"e2e-closed","status":"closed","organization_id":"org1","availability_zone_id":"z1","alert_email":null,"billing_reference":null,"immutable_storage":false,"retention_days":null,"created_at":"2026-09-24T00:00:00Z"}`

	var b strings.Builder

	b.WriteString(`{"projects":[`)

	for b.Len() < n {
		if count > 0 {
			b.WriteByte(',')
		}

		b.WriteString(item)

		count++
	}

	b.WriteString(`]}`)

	return b.String(), count
}

// The dev e2e organization's project list was over 4 MiB unpacked and came
// back as "unexpected end of JSON input" (api_test_cli, December 2026).
func TestLargeResponseIsReadWhole(t *testing.T) {
	body, count := projectListOfSize(6 << 20)

	f := newFakeAPI(t)
	f.api = jsonAPI(http.StatusOK, body)

	var waits []time.Duration

	projects, err := f.client(&waits).ListProjects(context.Background(), "org1")
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}

	if len(projects) != count {
		t.Errorf("got %d projects, want %d", len(projects), count)
	}
}

func TestResponseOverLimitIsAClearError(t *testing.T) {
	cases := []struct {
		name    string
		extra   int
		wantErr bool
	}{
		{"exactly at the limit", 0, false},
		{"one byte over", 1, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := projectListOfSize(4096)
			limit := int64(len(body))
			body += strings.Repeat(" ", tc.extra) // trailing space is valid JSON

			f := newFakeAPI(t)
			f.api = jsonAPI(http.StatusOK, body)

			var waits []time.Duration

			c := f.client(&waits)
			c.maxResponse = limit

			_, err := c.ListProjects(context.Background(), "org1")
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("ListProjects: %v", err)
				}

				return
			}

			if !errors.Is(err, ErrResponseTooLarge) {
				t.Fatalf("err = %v, want ErrResponseTooLarge", err)
			}

			if msg := err.Error(); !strings.Contains(msg, "GET /organizations/org1/projects") || strings.Contains(msg, "JSON") {
				t.Errorf("err = %q, want the request named and no JSON decode error", msg)
			}
		})
	}
}

func TestIsNotFound(t *testing.T) {
	f := newFakeAPI(t)
	f.api = jsonAPI(http.StatusNotFound, `{"error":"not_found"}`)

	var waits []time.Duration

	c := f.client(&waits)

	_, err := c.GetProject(context.Background(), "missing")
	if !IsNotFound(err) {
		t.Errorf("IsNotFound(%v) = false", err)
	}

	if IsNotFound(&APIError{Status: http.StatusForbidden, Code: "permission_denied"}) {
		t.Error("403 must not count as not found")
	}

	if IsNotFound(errors.New("network")) {
		t.Error("a plain error must not count as not found")
	}
}

func TestRequestShapes(t *testing.T) {
	f := newFakeAPI(t)

	type seen struct {
		method, path, body string
	}

	var got []seen

	f.api = func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		if r.Body != nil {
			buf := make([]byte, 4096)
			n, _ := r.Body.Read(buf)
			b.Write(buf[:n])
		}

		got = append(got, seen{r.Method, r.URL.EscapedPath(), b.String()})

		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.URL.Path == "/api/v1/whoami":
			_, _ = w.Write([]byte(`{"service_account":"sa-ci","owner_id":"u1","owner_email":"o@example.com","organizations":{"org1":"owner"}}`))
		case strings.HasSuffix(r.URL.Path, "/projects") && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"projects":[{"id":"p1","name":"a","status":"active","organization_id":"org1","availability_zone_id":"z1","alert_email":null,"billing_reference":"x","immutable_storage":true,"retention_days":30,"created_at":"2026-09-24T00:00:00Z"}]}`))
		case strings.HasSuffix(r.URL.Path, "/tokens") && r.Method == http.MethodPost:
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"token":{"id":"t1","type":"read","secret":"s3cr3t"}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	}

	var waits []time.Duration

	c := f.client(&waits)
	ctx := context.Background()

	who, err := c.Whoami(ctx)
	if err != nil || who.ServiceAccount != "sa-ci" || who.Organizations["org1"] != "owner" {
		t.Fatalf("Whoami = %+v, %v", who, err)
	}

	projects, err := c.ListProjects(ctx, "org 1")
	if err != nil || len(projects) != 1 || projects[0].AlertEmail != nil || *projects[0].BillingReference != "x" || *projects[0].RetentionDays != 30 {
		t.Fatalf("ListProjects = %+v, %v", projects, err)
	}

	tok, err := c.CreateToken(ctx, "p1", map[string]any{"type": "read", "operating_system": "Linux"})
	if err != nil || tok.Secret != "s3cr3t" {
		t.Fatalf("CreateToken = %+v, %v", tok, err)
	}

	if err := c.DeleteToken(ctx, "p1", "t1"); err != nil {
		t.Fatal(err)
	}

	if _, err := c.CloseProject(ctx, "p1"); err != nil {
		t.Fatal(err)
	}

	want := []seen{
		{"GET", "/api/v1/whoami", ""},
		{"GET", "/api/v1/organizations/org%201/projects", ""}, // path-escaped
		{"POST", "/api/v1/projects/p1/tokens", `{"operating_system":"Linux","type":"read"}`},
		{"DELETE", "/api/v1/projects/p1/tokens/t1", ""},
		{"POST", "/api/v1/projects/p1/close", ""},
	}
	if len(got) != len(want) {
		t.Fatalf("requests = %+v, want %+v", got, want)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Errorf("request #%d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestRetryAfterParsing(t *testing.T) {
	cases := []struct {
		header  string
		attempt int
		want    time.Duration
	}{
		{"", 1, 2 * time.Second},
		{"", 3, 8 * time.Second},
		{"12", 1, 12 * time.Second},
		{" 5 ", 2, 5 * time.Second},
		{"0", 1, 2 * time.Second},       // zero or negative → backoff
		{"garbage", 2, 4 * time.Second}, // http-date is not honored: backoff
		{"999", 1, 65 * time.Second},    // capped just above the one-minute window
	}
	for _, tc := range cases {
		if got := retryAfter(tc.header, tc.attempt); got != tc.want {
			t.Errorf("retryAfter(%q, %d) = %v, want %v", tc.header, tc.attempt, got, tc.want)
		}
	}
}
