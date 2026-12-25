package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
)

// Credentials file the CLI searches when activating a service account without
// an explicit key, like the STACKIT CLI's ~/.stackit/credentials.json. A JSON
// object keyed by environment variable names:
//
//	{"LIONBACKUP_API_KEY": "<key>"}
//
// LIONBACKUP_CREDENTIALS_PATH points at another file.
//
//nolint:gosec // G101: file and variable names, no credentials
const (
	credentialsFolder      = ".lionbackup-cli"
	credentialsFileName    = "credentials.json"
	envCredentialsPathName = "LIONBACKUP_CREDENTIALS_PATH"
)

// ErrNotAuthenticated: neither an access token, an API key in the
// environment nor an activated service account.
var ErrNotAuthenticated = errors.New("not authenticated")

// Credentials is what a command authenticates with: either a ready access
// token (LIONBACKUP_ACCESS_TOKEN) or a service account API key, with a cache
// for the token the key is exchanged for when it is a stored one.
type Credentials struct {
	AccessToken string
	APIKey      string
	// Stored is true for the key of an activated service account. Only then
	// is the exchanged token cached in the auth storage: a key from the
	// environment belongs to a CI job and leaves nothing behind.
	Stored bool
}

// GetCredentials returns the credentials of the current run in the order
// LIONBACKUP_ACCESS_TOKEN, LIONBACKUP_API_KEY, activated service account.
func GetCredentials(p *print.Printer) (*Credentials, error) {
	if token := strings.TrimSpace(os.Getenv(envAccessTokenName)); token != "" {
		p.Debug(print.DebugLevel, "authenticating with the access token from %s", envAccessTokenName)

		return &Credentials{AccessToken: token}, nil
	}

	if key := strings.TrimSpace(os.Getenv(envAPIKeyName)); key != "" {
		p.Debug(print.DebugLevel, "authenticating with the service account key from %s", envAPIKeyName)

		return &Credentials{APIKey: key}, nil
	}

	flow, err := GetAuthFlow()
	if err != nil {
		// Nothing stored yet: neither keyring entry nor fallback file.
		if errors.Is(err, fs.ErrNotExist) {
			p.Debug(print.DebugLevel, "no stored credentials: %v", err)

			return nil, ErrNotAuthenticated
		}

		return nil, fmt.Errorf("get authentication flow: %w", err)
	}

	if flow != AUTH_FLOW_SERVICE_ACCOUNT_KEY {
		return nil, ErrNotAuthenticated
	}

	key, err := GetAuthField(API_KEY)
	if err != nil {
		return nil, fmt.Errorf("get service account key: %w", err)
	}

	if key == "" {
		return nil, ErrNotAuthenticated
	}

	p.Debug(print.DebugLevel, "authenticating with the activated service account key")

	return &Credentials{APIKey: key, Stored: true}, nil
}

// FindAPIKey looks for a key when activate-service-account got none: the
// environment variable LIONBACKUP_API_KEY, then the credentials file.
func FindAPIKey(p *print.Printer) (string, error) {
	if key := strings.TrimSpace(os.Getenv(envAPIKeyName)); key != "" {
		p.Debug(print.DebugLevel, "using the service account key from %s", envAPIKeyName)

		return key, nil
	}

	path := os.Getenv(envCredentialsPathName)
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find home directory: %w", err)
		}

		path = filepath.Join(home, credentialsFolder, credentialsFileName)
	}

	raw, err := os.ReadFile(path) //nolint:gosec // the path is the user's own credentials file
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf("read credentials file %s: %w", path, err)
	}

	var creds map[string]string
	if err := json.Unmarshal(raw, &creds); err != nil {
		return "", fmt.Errorf("parse credentials file %s: %w", path, err)
	}

	key := strings.TrimSpace(creds[envAPIKeyName])
	if key != "" {
		p.Debug(print.DebugLevel, "using the service account key from %s", path)
	}

	return key, nil
}

// ActivateServiceAccount stores the key and what GET /whoami answered for it,
// replacing whatever the profile held before.
func ActivateServiceAccount(apiKey, serviceAccount, ownerEmail string) error {
	for _, key := range authFieldKeys {
		_ = DeleteAuthField(key)
	}

	return SetAuthFieldMap(map[authFieldKey]string{
		authFlowType:    string(AUTH_FLOW_SERVICE_ACCOUNT_KEY),
		API_KEY:         apiKey,
		SERVICE_ACCOUNT: serviceAccount,
		OWNER_EMAIL:     ownerEmail,
	})
}

// APIKeyFallbackFile returns the path of the active profile's fallback file
// when the API key ended up there instead of in the keyring (no keyring on
// servers and in containers, or a value too large for it), else "".
func APIKeyFallbackFile() string {
	profile, err := config.GetProfile()
	if err != nil {
		return ""
	}

	if _, err := getAuthFieldFromEncodedTextFile(profile, API_KEY); err != nil {
		return ""
	}

	return filepath.Join(config.GetProfileFolderPath(profile), textFileName)
}

// storageTokenCache keeps the exchanged JWT of an activated service account in
// the auth storage (sdk.TokenCache).
type storageTokenCache struct {
	p *print.Printer
}

func (c storageTokenCache) Load() (string, time.Time) {
	fields := map[authFieldKey]string{ACCESS_TOKEN: "", ACCESS_TOKEN_EXPIRES_AT_UNIX: ""}
	if err := GetAuthFieldMap(fields); err != nil {
		return "", time.Time{}
	}

	unix, err := strconv.ParseInt(fields[ACCESS_TOKEN_EXPIRES_AT_UNIX], 10, 64)
	if err != nil {
		return "", time.Time{}
	}

	return fields[ACCESS_TOKEN], time.Unix(unix, 0)
}

func (c storageTokenCache) Store(token string, until time.Time) {
	err := SetAuthFieldMap(map[authFieldKey]string{
		ACCESS_TOKEN:                 token,
		ACCESS_TOKEN_EXPIRES_AT_UNIX: strconv.FormatInt(until.Unix(), 10),
	})
	if err != nil {
		c.p.Debug(print.WarningLevel, "cache the access token: %v", err)
	}
}

// TokenCache returns the cache for the activated service account's tokens.
func TokenCache(p *print.Printer) interface {
	Load() (string, time.Time)
	Store(string, time.Time)
} {
	return storageTokenCache{p: p}
}
