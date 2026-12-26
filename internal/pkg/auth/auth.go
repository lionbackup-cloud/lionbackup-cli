package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	pkgErrors "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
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

	err := CheckActivated()
	if err != nil {
		p.Debug(print.DebugLevel, "no stored credentials: %v", err)

		return nil, err
	}

	key, err := GetAuthField(API_KEY)
	if err != nil {
		return nil, storageError(err)
	}

	if key == "" {
		return nil, ErrNotAuthenticated
	}

	p.Debug(print.DebugLevel, "authenticating with the activated service account key")

	return &Credentials{APIKey: key, Stored: true}, nil
}

// CheckActivated returns nil when the active profile has an activated service
// account, ErrNotAuthenticated when it has none, or why that cannot be told.
func CheckActivated() error {
	flow, err := GetAuthFlow()
	if err != nil {
		return storageError(err)
	}

	if flow != AUTH_FLOW_SERVICE_ACCOUNT_KEY {
		return ErrNotAuthenticated
	}

	return nil
}

// WarnIfNotActivated tells the user what is missing before the profile that has
// just become active can be used.
func WarnIfNotActivated(p *print.Printer, profileLabel string) {
	err := CheckActivated()

	switch {
	case err == nil:
	case errors.Is(err, ErrNotAuthenticated):
		p.Warn("The %s is not authenticated, please authenticate using the 'lionbackup-cli auth activate-service-account' command.\n", profileLabel)
	default:
		p.Warn("Could not check whether the %s is authenticated: %v\n", profileLabel, err)
	}
}

// storageError tells "nothing is stored" from a storage that cannot be read,
// such as a locked keyring.
func storageError(err error) error {
	var keyringErr *pkgErrors.KeyringUnavailableError

	switch {
	case errors.Is(err, errDamagedTextFile):
		return fmt.Errorf("%w. Activate the service account again: lionbackup-cli auth activate-service-account --api-key -", err)
	case errors.As(err, &keyringErr):
		return keyringErr
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, errValueNotFound):
		return ErrNotAuthenticated
	default:
		return fmt.Errorf("read the stored credentials: %w", err)
	}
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
	err := SetAuthFieldMap(map[authFieldKey]string{
		authFlowType:    string(AUTH_FLOW_SERVICE_ACCOUNT_KEY),
		API_KEY:         apiKey,
		SERVICE_ACCOUNT: serviceAccount,
		OWNER_EMAIL:     ownerEmail,
	})
	if err != nil {
		return err
	}

	// The token of the key before. It is bound to that key (cachedToken), so it
	// would not be used in any case.
	for _, key := range []authFieldKey{ACCESS_TOKEN, ACCESS_TOKEN_EXPIRES_AT_UNIX} {
		_ = DeleteAuthField(key)
	}

	return nil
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

	return textFilePath(profile)
}

// storageTokenCache keeps the exchanged JWT of an activated service account in
// the auth storage (sdk.TokenCache).
type storageTokenCache struct {
	p       *print.Printer
	binding string
}

// cachedToken is the value of ACCESS_TOKEN: one entry, so that a token never
// meets the expiry of another one.
type cachedToken struct {
	Token         string `json:"token"`
	ExpiresAtUnix int64  `json:"expires_at_unix"`
	// Binding names the token endpoint and the key the token was exchanged
	// with. A profile pointed at another environment, or activated with another
	// key, does not get it.
	Binding string `json:"binding"`
}

func (c storageTokenCache) Load() (string, time.Time) {
	raw, err := GetAuthField(ACCESS_TOKEN)
	if err != nil {
		return "", time.Time{}
	}

	var cached cachedToken
	if err := json.Unmarshal([]byte(raw), &cached); err != nil || cached.Binding != c.binding {
		return "", time.Time{}
	}

	return cached.Token, time.Unix(cached.ExpiresAtUnix, 0)
}

func (c storageTokenCache) Store(token string, until time.Time) {
	raw, err := json.Marshal(cachedToken{Token: token, ExpiresAtUnix: until.Unix(), Binding: c.binding})
	if err == nil {
		err = SetAuthField(ACCESS_TOKEN, string(raw))
	}

	if err != nil {
		c.p.Debug(print.WarningLevel, "cache the access token: %v", err)
	}
}

// TokenCache returns the cache for the tokens the activated service account's
// key is exchanged for at tokenEndpoint.
func TokenCache(p *print.Printer, tokenEndpoint, apiKey string) interface {
	Load() (string, time.Time)
	Store(string, time.Time)
} {
	sum := sha256.Sum256([]byte(tokenEndpoint + "\n" + apiKey))

	return storageTokenCache{p: p, binding: hex.EncodeToString(sum[:])}
}
