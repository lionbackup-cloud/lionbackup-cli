package sdk

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/goccy/go-yaml"
)

type memoryCache struct {
	token  string
	until  time.Time
	stores int
}

func (m *memoryCache) Load() (string, time.Time) { return m.token, m.until }

func (m *memoryCache) Store(token string, until time.Time) {
	m.token, m.until = token, until
	m.stores++
}

// refuse answers 401 to one token and body to every other one.
func refuse(token, body string, calls *atomic.Int32) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)

		if token == "*" || r.Header.Get("Authorization") == "Bearer "+token {
			jsonAPI(http.StatusUnauthorized, `{"error":"invalid_token"}`)(w, r)
			return
		}

		jsonAPI(http.StatusOK, body)(w, r)
	}
}

func TestRefusedCachedTokenIsRenewedOnce(t *testing.T) {
	requests := map[string]func(*Client) error{
		"json": func(c *Client) error {
			_, err := c.Zones(context.Background())
			return err
		},
		"download": func(c *Client) error {
			_, err := c.download(context.Background(), "/zones", nil, nil)
			return err
		},
	}

	for name, request := range requests {
		t.Run(name, func(t *testing.T) {
			var (
				calls atomic.Int32
				waits []time.Duration
			)

			f := newFakeAPI(t)
			f.api = refuse("stale", `{"zones":[]}`, &calls)
			cache := &memoryCache{token: "stale", until: time.Now().Add(10 * time.Minute)}
			c := f.client(&waits)
			c.tokenCache = cache

			if err := request(c); err != nil {
				t.Fatalf("request: %v", err)
			}

			if calls.Load() != 2 || f.tokenCalls.Load() != 1 || cache.token == "stale" {
				t.Errorf("%d requests, %d exchanges, cached %q; want 2, 1 and the new token", calls.Load(), f.tokenCalls.Load(), cache.token)
			}

			// Refused again: the API's answer, no endless loop.
			calls.Store(0)

			f.api = refuse("*", "", &calls)

			if err := request(c); !IsCode(err, "invalid_token") {
				t.Errorf("got %v, want invalid_token", err)
			}

			if calls.Load() != 2 {
				t.Errorf("%d requests, want 2", calls.Load())
			}
		})
	}
}

func TestReadyTokenIsNotRenewed(t *testing.T) {
	var calls atomic.Int32

	f := newFakeAPI(t)
	f.api = refuse("*", "", &calls)
	c := New(WithAPIBase(f.srv.URL+"/api/v1"), WithTokenURL(f.srv.URL+"/application/o/token/"), WithAccessToken("ready"))

	if _, err := c.Zones(context.Background()); !IsCode(err, "invalid_token") {
		t.Errorf("got %v, want invalid_token", err)
	}

	if _, err := c.RenewAccessToken(context.Background(), "ready"); !errors.Is(err, ErrNoCredentials) {
		t.Errorf("got %v, want ErrNoCredentials", err)
	}

	if calls.Load() != 1 || f.tokenCalls.Load() != 0 {
		t.Errorf("%d requests, %d exchanges; want 1 and 0", calls.Load(), f.tokenCalls.Load())
	}
}

func TestOnlyARefusedKeyIsReportedAsOne(t *testing.T) {
	for status, refused := range map[int]bool{
		http.StatusBadRequest: true, http.StatusUnauthorized: true,
		http.StatusForbidden: false, http.StatusTooManyRequests: false, http.StatusBadGateway: false,
	} {
		var waits []time.Duration

		f := newFakeAPI(t)
		f.tokenStatus = status

		if _, err := f.client(&waits).AccessToken(context.Background()); err == nil || errors.Is(err, ErrKeyRefused) != refused {
			t.Errorf("HTTP %d: got %v, key refused should be %v", status, err, refused)
		}
	}

	c := NewClient("http://127.0.0.1:1/", "http://127.0.0.1:1/", "key")
	if _, err := c.AccessToken(context.Background()); err == nil || errors.Is(err, ErrKeyRefused) {
		t.Errorf("no connection: got %v", err)
	}
}

func TestRetryNotice(t *testing.T) {
	var (
		calls   atomic.Int32
		waits   []time.Duration
		notices []time.Duration
	)

	f := newFakeAPI(t)
	f.api = func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) <= 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}

		jsonAPI(http.StatusOK, `{"zones":[]}`)(w, r)
	}

	c := f.client(&waits)
	WithRetryNotice(func(status int, wait time.Duration) {
		if status != http.StatusServiceUnavailable {
			t.Errorf("status = %d", status)
		}

		notices = append(notices, wait)
	})(c)

	if _, err := c.Zones(context.Background()); err != nil {
		t.Fatal(err)
	}

	if len(notices) != 2 || !reflect.DeepEqual(notices, waits) {
		t.Errorf("notices %v, waits %v; want the same two", notices, waits)
	}
}

func TestZoneTimeoutCountsTheRequests(t *testing.T) {
	const (
		answerTime = 150 * time.Millisecond
		timeout    = 400 * time.Millisecond
	)

	notReady := map[string]string{ //nolint:gosec // G101: answers of a fake API
		"/api/v1/projects/p/tokens":           `{"tokens":[{"id":"t","zone_ready":false}]}`,
		"/api/v1/projects/p/backup-allowlist": `{"backup_allowlist":{"revision":3,"zone_ready":false}}`,
	}

	f := newFakeAPI(t)
	f.api = func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(answerTime)
		jsonAPI(http.StatusOK, notReady[r.URL.Path])(w, r)
	}

	waiting := map[string]func(context.Context, *Client) error{
		"token": func(ctx context.Context, c *Client) error {
			_, err := c.WaitZoneReady(ctx, "p", "t", timeout)
			return err
		},
		"allowlist": func(ctx context.Context, c *Client) error {
			ready := false
			_, err := c.WaitBackupAllowlistZoneReady(ctx, "p", &Allowlist{Revision: 3, ZoneReady: &ready}, timeout)
			return err
		},
	}

	for name, wait := range waiting {
		t.Run(name, func(t *testing.T) {
			c := NewClient(f.srv.URL+"/api/v1", f.srv.URL+"/application/o/token/", "key")
			start := time.Now()

			err := wait(context.Background(), c)
			if !errors.Is(err, ErrZoneSyncTimeout) {
				t.Errorf("got %v, want ErrZoneSyncTimeout", err)
			}

			if took := time.Since(start); took < timeout || took > timeout+answerTime {
				t.Errorf("took %s with a timeout of %s", took, timeout)
			}

			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			if err := wait(ctx, c); !errors.Is(err, context.Canceled) || errors.Is(err, ErrZoneSyncTimeout) {
				t.Errorf("canceled by the caller: got %v", err)
			}
		})
	}
}

func TestZoneWaitEndsWhenReady(t *testing.T) {
	var (
		calls atomic.Int32
		waits []time.Duration
	)

	f := newFakeAPI(t)
	f.api = func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) < 3 {
			jsonAPI(http.StatusOK, `{"tokens":[{"id":"t","zone_ready":false}]}`)(w, r)
			return
		}

		jsonAPI(http.StatusOK, `{"tokens":[{"id":"t","zone_ready":true}]}`)(w, r)
	}
	c := f.client(&waits)

	if _, err := c.WaitZoneReady(context.Background(), "p", "t", time.Minute); err != nil {
		t.Fatal(err)
	}

	if want := zoneReadyPauses[:2]; !reflect.DeepEqual(waits, want) {
		t.Errorf("pauses %v, want %v", waits, want)
	}

	if _, err := c.WaitZoneReady(context.Background(), "p", "other", time.Minute); err == nil || !strings.Contains(err.Error(), "missing") {
		t.Errorf("a token that is not listed: got %v", err)
	}
}

// YAML output has the fields of the JSON output, on the same level.
func TestYAMLHasTheShapeOfJSON(t *testing.T) {
	for _, value := range []any{OrganizationDetail{}, PartnerCustomer{}, OrganizationPartner{}} {
		var fromJSON, fromYAML map[string]any

		raw, err := json.Marshal(value)
		if err == nil {
			err = json.Unmarshal(raw, &fromJSON)
		}

		if err != nil {
			t.Fatal(err)
		}

		raw, err = yaml.MarshalWithOptions(value, yaml.UseJSONMarshaler())
		if err == nil {
			err = yaml.Unmarshal(raw, &fromYAML)
		}

		if err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(fromJSON, fromYAML) {
			t.Errorf("%T:\nJSON %v\nYAML %v", value, fromJSON, fromYAML)
		}
	}
}

func TestFinishRequest(t *testing.T) {
	var calls atomic.Int32

	f := newFakeAPI(t)
	c := NewClient(f.srv.URL+"/api/v1", f.srv.URL+"/application/o/token/", "key")

	if _, err := c.AccessToken(context.Background()); err != nil {
		t.Fatal(err)
	}

	create := func(answer http.HandlerFunc) (*CreatedToken, error) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		calls.Store(0)

		f.api = func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			cancel()
			time.Sleep(50 * time.Millisecond)
			answer(w, r)
		}

		return c.CreateToken(FinishRequest(ctx), "p", map[string]any{"type": "write"})
	}

	token, err := create(jsonAPI(http.StatusCreated, `{"token":{"id":"t","secret":"s3cr3t"}}`))
	if err != nil || token.Secret != "s3cr3t" {
		t.Errorf("canceled during the request: got %v, %v, want the token", token, err)
	}

	token, err = create(jsonAPI(http.StatusTooManyRequests, `{"error":"rate_limited"}`))
	if !errors.Is(err, context.Canceled) || token != nil || calls.Load() != 1 {
		t.Errorf("canceled before a retry: got %v, %v after %d requests, want context.Canceled after 1", token, err, calls.Load())
	}
}
