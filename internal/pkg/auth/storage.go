package auth

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	pkgErrors "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"

	"github.com/zalando/go-keyring"
)

// Name of an auth-related field
type authFieldKey string

// Possible values of authentication flows
type AuthFlow string

//nolint:gosec // G101: names of the keyring service, file and variables, no credentials
const (
	keyringService     = "lionbackup-cli"
	textFileName       = "cli-auth-storage.txt"
	envAccessTokenName = "LIONBACKUP_ACCESS_TOKEN"
	envAPIKeyName      = "LIONBACKUP_API_KEY"
)

const (
	// API_KEY is the service account's API key from the portal (Developer).
	API_KEY authFieldKey = "api_key"
	// ACCESS_TOKEN and ACCESS_TOKEN_EXPIRES_AT_UNIX cache the JWT the key was
	// last exchanged for, so not every command pays a token exchange.
	ACCESS_TOKEN                 authFieldKey = "access_token"
	ACCESS_TOKEN_EXPIRES_AT_UNIX authFieldKey = "access_token_expires_at_unix"
	// SERVICE_ACCOUNT and OWNER_EMAIL are what GET /whoami answered on
	// activation, for config profile list and auth whoami without a request.
	SERVICE_ACCOUNT authFieldKey = "service_account"
	OWNER_EMAIL     authFieldKey = "owner_email"
)

const (
	authFlowType                  authFieldKey = "auth_flow_type"
	AUTH_FLOW_SERVICE_ACCOUNT_KEY AuthFlow     = "sa_key"
)

// Returns all auth field keys managed by the auth storage
var authFieldKeys = []authFieldKey{
	API_KEY,
	ACCESS_TOKEN,
	ACCESS_TOKEN_EXPIRES_AT_UNIX,
	SERVICE_ACCOUNT,
	OWNER_EMAIL,
	authFlowType,
}

func SetAuthFlow(value AuthFlow) error {
	return SetAuthField(authFlowType, string(value))
}

// Sets the values in the auth storage according to the given map
func SetAuthFieldMap(keyMap map[authFieldKey]string) error {
	for key, value := range keyMap {
		err := SetAuthField(key, value)
		if err != nil {
			return fmt.Errorf("set auth field \"%s\": %w", key, err)
		}
	}

	return nil
}

func SetAuthField(key authFieldKey, value string) error {
	activeProfile, err := config.GetProfile()
	if err != nil {
		return fmt.Errorf("get profile: %w", err)
	}

	return setAuthFieldWithProfile(activeProfile, key, value)
}

func setAuthFieldWithProfile(profile string, key authFieldKey, value string) error {
	err := setAuthFieldInKeyring(profile, key, value)
	if err != nil {
		errFallback := setAuthFieldInEncodedTextFile(profile, key, value)
		if errFallback != nil {
			return fmt.Errorf("write to keyring failed (%w), try writing to encoded text file: %w", err, errFallback)
		}
		// If writing to the text file succeeded as a fallback, clean up any stale key in the keyring
		// so GetAuthField won't return outdated credentials.
		errDelete := deleteAuthFieldInKeyring(profile, key)
		if errDelete != nil {
			// Ignore if key was not found or platform does not support keyring
			if errors.Is(errDelete, keyring.ErrNotFound) || errors.Is(errDelete, keyring.ErrUnsupportedPlatform) {
				return nil
			}
			// If delete failed for the same reason as write (e.g. D-Bus missing, daemon unavailable,
			// or headless CI/Docker environment), ignore as the keyring service is non-functional.
			if errDelete.Error() == err.Error() {
				return nil
			}

			return fmt.Errorf("cleanup stale key from keyring: %w", errDelete)
		}
	} else {
		// If writing to the keyring succeeded, clean up any old entry from the encoded text file.
		errCleanup := deleteAuthFieldInEncodedTextFile(profile, key)
		if errCleanup != nil {
			return fmt.Errorf("saved to keyring, but failed to clean up legacy fallback file: %w", errCleanup)
		}
	}

	return nil
}

func setAuthFieldInKeyring(activeProfile string, key authFieldKey, value string) error {
	if activeProfile != config.DefaultProfileName {
		activeProfileKeyring := filepath.Join(keyringService, activeProfile)
		return keyring.Set(activeProfileKeyring, string(key), value)
	}

	return keyring.Set(keyringService, string(key), value)
}

func DeleteAuthField(key authFieldKey) error {
	activeProfile, err := config.GetProfile()
	if err != nil {
		return fmt.Errorf("get profile: %w", err)
	}

	return deleteAuthFieldWithProfile(activeProfile, key)
}

func deleteAuthFieldWithProfile(profile string, key authFieldKey) error {
	var errKeyring, errFile error

	err := deleteAuthFieldInKeyring(profile, key)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		errKeyring = err
	}

	err = deleteAuthFieldInEncodedTextFile(profile, key)
	if err != nil {
		errFile = err
	}

	if errKeyring != nil && errFile != nil {
		return fmt.Errorf("delete from keyring: %w, delete from encoded text file: %w", errKeyring, errFile)
	}

	return nil
}

func deleteAuthFieldInEncodedTextFile(activeProfile string, key authFieldKey) error {
	textFileDir := config.GetProfileFolderPath(activeProfile)
	textFilePath := filepath.Join(textFileDir, textFileName)

	contentEncoded, err := os.ReadFile(textFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read file: %w", err)
	}

	contentBytes, err := base64.StdEncoding.DecodeString(string(contentEncoded))
	if err != nil {
		return fmt.Errorf("decode file: %w", err)
	}

	content := map[authFieldKey]string{}

	err = json.Unmarshal(contentBytes, &content)
	if err != nil {
		return fmt.Errorf("unmarshal file: %w", err)
	}

	if _, ok := content[key]; !ok {
		return nil
	}

	delete(content, key)

	if len(content) == 0 {
		err = os.Remove(textFilePath)
		if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("remove empty encoded text file: %w", err)
		}

		return nil
	}

	contentBytes, err = json.Marshal(content)
	if err != nil {
		return fmt.Errorf("marshal file: %w", err)
	}

	contentEncoded = []byte(base64.StdEncoding.EncodeToString(contentBytes))

	err = os.WriteFile(textFilePath, contentEncoded, 0o600)
	if err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	return nil
}

func deleteAuthFieldInKeyring(activeProfile string, key authFieldKey) error {
	keyringServiceLocal := keyringService
	if activeProfile != config.DefaultProfileName {
		keyringServiceLocal = filepath.Join(keyringService, activeProfile)
	}

	return keyring.Delete(keyringServiceLocal, string(key))
}

func setAuthFieldInEncodedTextFile(activeProfile string, key authFieldKey, value string) error {
	err := createEncodedTextFile(activeProfile)
	if err != nil {
		return err
	}

	textFileDir := config.GetProfileFolderPath(activeProfile)
	textFilePath := filepath.Join(textFileDir, textFileName)

	contentEncoded, err := os.ReadFile(textFilePath)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}

	contentBytes, err := base64.StdEncoding.DecodeString(string(contentEncoded))
	if err != nil {
		return fmt.Errorf("decode file: %w", err)
	}

	content := map[authFieldKey]string{}

	err = json.Unmarshal(contentBytes, &content)
	if err != nil {
		return fmt.Errorf("unmarshal file: %w", err)
	}

	content[key] = value

	contentBytes, err = json.Marshal(content)
	if err != nil {
		return fmt.Errorf("marshal file: %w", err)
	}

	contentEncoded = []byte(base64.StdEncoding.EncodeToString(contentBytes))

	err = os.WriteFile(textFilePath, contentEncoded, 0o600)
	if err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	return nil
}

// Populates the values in the given map according to the auth storage
func GetAuthFieldMap(keyMap map[authFieldKey]string) error {
	for key := range keyMap {
		value, err := GetAuthField(key)
		if err != nil {
			return fmt.Errorf("get auth field \"%s\": %w", key, err)
		}

		keyMap[key] = value
	}

	return nil
}

func GetAuthFlow() (AuthFlow, error) {
	value, err := GetAuthField(authFlowType)
	return AuthFlow(value), err
}

func GetAuthField(key authFieldKey) (string, error) {
	activeProfile, err := config.GetProfile()
	if err != nil {
		return "", fmt.Errorf("get profile: %w", err)
	}

	return getAuthFieldWithProfile(activeProfile, key)
}

func getAuthFieldWithProfile(profile string, key authFieldKey) (string, error) {
	value, err := getAuthFieldFromKeyring(profile, key)
	if err != nil {
		var errFallback error

		value, errFallback = getAuthFieldFromEncodedTextFile(profile, key)
		if errFallback != nil {
			return "", fmt.Errorf("read from keyring: %w, read from encoded file as fallback: %w", err, errFallback)
		}
	}

	return value, nil
}

func getAuthFieldFromKeyring(activeProfile string, key authFieldKey) (string, error) {
	if activeProfile != config.DefaultProfileName {
		activeProfileKeyring := filepath.Join(keyringService, activeProfile)
		return keyring.Get(activeProfileKeyring, string(key))
	}

	return keyring.Get(keyringService, string(key))
}

func getAuthFieldFromEncodedTextFile(activeProfile string, key authFieldKey) (string, error) {
	textFileDir := config.GetProfileFolderPath(activeProfile)
	textFilePath := filepath.Join(textFileDir, textFileName)

	contentEncoded, err := os.ReadFile(textFilePath)
	if err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}

	contentBytes, err := base64.StdEncoding.DecodeString(string(contentEncoded))
	if err != nil {
		return "", fmt.Errorf("decode file: %w", err)
	}

	var content map[authFieldKey]string

	err = json.Unmarshal(contentBytes, &content)
	if err != nil {
		return "", fmt.Errorf("unmarshal file: %w", err)
	}

	value, ok := content[key]
	if !ok {
		return "", fmt.Errorf("value not found")
	}

	return value, nil
}

// Checks if the encoded text file exist.
// If it doesn't, creates it with the content "{}" encoded.
// If it does, does nothing (and returns nil).
func createEncodedTextFile(activeProfile string) error {
	textFileDir := config.GetProfileFolderPath(activeProfile)
	textFilePath := filepath.Join(textFileDir, textFileName)

	err := os.MkdirAll(textFileDir, 0o750)
	if err != nil {
		return fmt.Errorf("create file dir: %w", err)
	}

	_, err = os.Stat(textFilePath)
	if !os.IsNotExist(err) {
		return nil
	}

	contentEncoded := base64.StdEncoding.EncodeToString([]byte("{}"))

	err = os.WriteFile(textFilePath, []byte(contentEncoded), 0o600)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}

	return nil
}

// GetProfileEmail returns the service account and its owner associated with the given profile, as
// "<service account> (<owner email>)". If the profile is not authenticated, it returns an empty string.
func GetProfileEmail(profile string) string {
	value, err := getAuthFieldWithProfile(profile, authFlowType)
	if err != nil || AuthFlow(value) != AUTH_FLOW_SERVICE_ACCOUNT_KEY {
		return ""
	}

	account, err := getAuthFieldWithProfile(profile, SERVICE_ACCOUNT)
	if err != nil {
		return ""
	}

	owner, err := getAuthFieldWithProfile(profile, OWNER_EMAIL)
	if err != nil || owner == "" {
		return account
	}

	return fmt.Sprintf("%s (%s)", account, owner)
}

func LogoutUser() error {
	for _, key := range authFieldKeys {
		err := DeleteAuthField(key)
		if err != nil {
			return fmt.Errorf("delete auth field \"%s\": %w", key, err)
		}
	}

	activeProfile, err := config.GetProfile()
	if err != nil {
		return fmt.Errorf("get profile: %w", err)
	}

	textFileDir := config.GetProfileFolderPath(activeProfile)
	textFilePath := filepath.Join(textFileDir, textFileName)

	err = os.Remove(textFilePath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove auth storage file: %w", err)
	}

	return nil
}

func DeleteProfileAuth(profile string) error {
	err := config.ValidateProfile(profile)
	if err != nil {
		return fmt.Errorf("validate profile: %w", err)
	}

	if profile == config.DefaultProfileName {
		return &pkgErrors.DeleteDefaultProfile{DefaultProfile: config.DefaultProfileName}
	}

	for _, key := range authFieldKeys {
		err := deleteAuthFieldWithProfile(profile, key)
		if err != nil {
			return fmt.Errorf("delete auth field \"%s\": %w", key, err)
		}
	}

	textFileDir := config.GetProfileFolderPath(profile)
	textFilePath := filepath.Join(textFileDir, textFileName)

	err = os.Remove(textFilePath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove auth storage file: %w", err)
	}

	return nil
}
