package cmd

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
)

// fakePlatform is the token endpoint and the API. It accepts one key.
type fakePlatform struct {
	validKey  string
	exchanges int
}

func startPlatform(t *testing.T) *fakePlatform {
	t.Helper()

	f := &fakePlatform{validKey: "KEY-A"}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token/", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("client_secret") != f.validKey { //nolint:gosec // G120: a test server
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		f.exchanges++
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "jwt-" + f.validKey, "expires_in": 900})
	})
	mux.HandleFunc("GET /api/v1/whoami", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Header.Get("Authorization") != "Bearer jwt-"+f.validKey {
			w.WriteHeader(http.StatusUnauthorized)

			_, _ = w.Write([]byte(`{"error":"invalid_token"}`))

			return
		}

		_, _ = w.Write([]byte(`{"service_account":"ci","owner_id":"7","owner_email":"owner@example.test","organizations":{"org-1":"owner"},"client_ip":"203.0.113.7"}`))
	})

	srv := httptest.NewTLSServer(mux)
	before := http.DefaultTransport
	http.DefaultTransport = srv.Client().Transport

	t.Cleanup(func() {
		http.DefaultTransport = before

		srv.Close()
	})

	t.Setenv("LIONBACKUP_ALLOWED_URL_DOMAIN", "127.0.0.1")
	t.Setenv("LIONBACKUP_API_CUSTOM_ENDPOINT", srv.URL+"/api/v1")
	t.Setenv("LIONBACKUP_TOKEN_CUSTOM_ENDPOINT", srv.URL+"/token/")

	return f
}

func mustRun(t *testing.T, stdin string, args ...string) (stdout, stderr string) {
	t.Helper()

	params, ok := run(t, stdin, args...)
	if !ok {
		t.Fatalf("%s failed: %s", strings.Join(args, " "), params.Err)
	}

	return params.Out.String(), params.Err.String()
}

func mustFail(t *testing.T, want string, args ...string) {
	t.Helper()

	params, ok := run(t, "", args...)
	if ok || !strings.Contains(params.Err.String(), want) {
		t.Errorf("%s: success %v, want a failure with %q, got: %s", strings.Join(args, " "), ok, want, params.Err)
	}
}

func TestAuthCommands(t *testing.T) {
	f := startPlatform(t)
	useOwnFolder(t)

	const notAuthenticated = "you are not authenticated"

	mustFail(t, notAuthenticated, "auth", "whoami")
	mustFail(t, notAuthenticated, "auth", "get-access-token")
	mustFail(t, "no API key", "auth", "activate-service-account")
	mustFail(t, "literal secrets are not supported", "auth", "activate-service-account", "--api-key", "KEY-A")

	out, _ := mustRun(t, "KEY-A\n", "auth", "activate-service-account", "--api-key", "-", "--only-print-access-token")
	if out != "jwt-KEY-A\n" {
		t.Errorf("--only-print-access-token printed %q", out)
	}

	mustFail(t, notAuthenticated, "auth", "whoami")

	out, stderr := mustRun(t, "KEY-A\n", "auth", "activate-service-account", "--api-key", "-")
	if !strings.Contains(out, "Service account: ci") || strings.Contains(stderr, "No keyring") {
		t.Errorf("activation printed %q and %q", out, stderr)
	}

	f.exchanges = 0

	for range 2 {
		out, _ = mustRun(t, "", "auth", "whoami", "-o", "json")
		if !strings.Contains(out, `"service_account": "ci"`) {
			t.Errorf("whoami printed %s", out)
		}
	}

	out, _ = mustRun(t, "", "auth", "get-access-token", "-o", "json")
	if !strings.Contains(out, `"access_token": "jwt-KEY-A"`) {
		t.Errorf("get-access-token printed %s", out)
	}

	if f.exchanges != 1 {
		t.Errorf("%d token exchanges for three commands, want 1", f.exchanges)
	}

	mustRun(t, "", "auth", "logout")
	mustFail(t, notAuthenticated, "auth", "whoami")
}

func TestActivationSources(t *testing.T) {
	startPlatform(t)

	dir := t.TempDir()
	keyFile, credentials := filepath.Join(dir, "key.txt"), filepath.Join(dir, "credentials.json")

	for path, content := range map[string]string{keyFile: "KEY-A\n", credentials: `{"LIONBACKUP_API_KEY": "KEY-A"}`} { //nolint:gosec // G101: the key of the fake platform
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("file", func(t *testing.T) {
		useOwnFolder(t)
		mustRun(t, "", "auth", "activate-service-account", "--api-key", "@"+keyFile)
	})
	t.Run("credentials file", func(t *testing.T) {
		useOwnFolder(t)
		t.Setenv("LIONBACKUP_CREDENTIALS_PATH", credentials)
		mustRun(t, "", "auth", "activate-service-account")
	})
	t.Run("environment", func(t *testing.T) {
		useOwnFolder(t)
		t.Setenv("LIONBACKUP_API_KEY", "KEY-A")
		mustRun(t, "", "auth", "activate-service-account")
	})
}

// A refused key and an unreachable platform are different problems.
func TestActivationNamesTheProblem(t *testing.T) {
	startPlatform(t)
	useOwnFolder(t)
	t.Setenv("LIONBACKUP_API_KEY", "KEY-WRONG")

	const wrongKey = "based on the provided service account credentials"

	mustFail(t, wrongKey, "auth", "activate-service-account")
	mustFail(t, "the API key was refused", "auth", "get-access-token")

	t.Setenv("LIONBACKUP_TOKEN_CUSTOM_ENDPOINT", "https://127.0.0.1:1/token/")

	for _, args := range [][]string{{"auth", "activate-service-account"}, {"auth", "get-access-token"}, {"curl", "https://127.0.0.1:1/"}} {
		params, ok := run(t, "", args...)
		if got := params.Err.String(); ok || !strings.Contains(got, "connection refused") || strings.Contains(got, wrongKey) || strings.Contains(got, "not authenticated") {
			t.Errorf("%v without a connection: %s", args, got)
		}
	}
}

func TestLogoutWithoutKeyring(t *testing.T) {
	startPlatform(t)
	useOwnFolder(t)
	keyring.MockInitWithError(errors.New("no secret service"))
	t.Cleanup(keyring.MockInit)

	_, stderr := mustRun(t, "KEY-A\n", "auth", "activate-service-account", "--api-key", "-")
	if !strings.Contains(stderr, "No keyring is available") {
		t.Errorf("activation does not warn about the file: %s", stderr)
	}

	_, stderr = mustRun(t, "", "auth", "logout")
	if !strings.Contains(stderr, "keyring cannot be reached") || !strings.Contains(stderr, "Successfully logged out") {
		t.Errorf("logout printed %s", stderr)
	}

	mustFail(t, "keyring cannot be reached", "auth", "logout")
}

func TestConfigProfileUnset(t *testing.T) {
	startPlatform(t)
	useOwnFolder(t)

	mustRun(t, "KEY-A\n", "auth", "activate-service-account", "--api-key", "-")
	mustRun(t, "", "config", "profile", "create", "other")

	mustFail(t, "you are not authenticated", "auth", "whoami")

	_, stderr := mustRun(t, "", "config", "profile", "unset")
	if !strings.Contains(stderr, "default profile will be used") || strings.Contains(stderr, "not authenticated") {
		t.Errorf("unset printed %s", stderr)
	}

	if profile, err := config.GetProfile(); err != nil || profile != config.DefaultProfileName {
		t.Errorf("active profile %q (%v)", profile, err)
	}

	mustRun(t, "", "auth", "whoami")
	mustRun(t, "", "auth", "logout")

	_, stderr = mustRun(t, "", "config", "profile", "unset")
	if !strings.Contains(stderr, "The default profile is not authenticated") {
		t.Errorf("unset does not say that the profile has no key: %s", stderr)
	}
}
