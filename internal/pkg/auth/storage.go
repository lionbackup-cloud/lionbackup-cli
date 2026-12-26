package auth

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	pkgErrors "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/fileutils"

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
	lockFileName       = "cli-auth-storage.lock"
	envAccessTokenName = "LIONBACKUP_ACCESS_TOKEN"
	envAPIKeyName      = "LIONBACKUP_API_KEY"
)

const (
	// API_KEY is the service account's API key from the portal (Developer).
	API_KEY authFieldKey = "api_key"
	// ACCESS_TOKEN caches the JWT the key was last exchanged for (cachedToken),
	// so not every command pays a token exchange.
	ACCESS_TOKEN authFieldKey = "access_token"
	// ACCESS_TOKEN_EXPIRES_AT_UNIX was written until 0.1.1; it is only deleted.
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

var (
	errValueNotFound = errors.New("value not found")
	// errDamagedTextFile: the fallback file holds nothing that can be read.
	errDamagedTextFile = errors.New("the stored credentials are damaged")
)

// Sets the values in the auth storage according to the given map
func SetAuthFieldMap(keyMap map[authFieldKey]string) error {
	activeProfile, err := config.GetProfile()
	if err != nil {
		return fmt.Errorf("get profile: %w", err)
	}

	return setAuthFieldsWithProfile(activeProfile, keyMap)
}

func SetAuthField(key authFieldKey, value string) error {
	return SetAuthFieldMap(map[authFieldKey]string{key: value})
}

func setAuthFieldWithProfile(profile string, key authFieldKey, value string) error {
	return setAuthFieldsWithProfile(profile, map[authFieldKey]string{key: value})
}

// setAuthFieldsWithProfile stores the fields in the keyring. What the keyring
// does not take goes into the fallback file, in one write.
func setAuthFieldsWithProfile(profile string, fields map[authFieldKey]string) error {
	var (
		errKeyring error
		inKeyring  []authFieldKey
	)

	inFile := map[authFieldKey]string{}

	for key, value := range fields {
		err := setAuthFieldInKeyring(profile, key, value)
		if err != nil {
			errKeyring = err
			inFile[key] = value

			continue
		}

		inKeyring = append(inKeyring, key)
	}

	// The file is read first, so an entry of a field that is in the keyring
	// now has to go.
	err := updateEncodedTextFile(profile, inFile, inKeyring)
	if err != nil {
		if errKeyring != nil {
			return fmt.Errorf("write to keyring failed (%w), try writing to encoded text file: %w", errKeyring, err)
		}

		return fmt.Errorf("saved to keyring, but failed to clean up the fallback file: %w", err)
	}

	// Best effort: an older value in a keyring that is out of reach is never
	// read while the file has the field, and logout reports it.
	for key := range inFile {
		_ = deleteAuthFieldInKeyring(profile, key)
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
	return updateEncodedTextFile(activeProfile, nil, []authFieldKey{key})
}

func deleteAuthFieldInKeyring(activeProfile string, key authFieldKey) error {
	keyringServiceLocal := keyringService
	if activeProfile != config.DefaultProfileName {
		keyringServiceLocal = filepath.Join(keyringService, activeProfile)
	}

	return keyring.Delete(keyringServiceLocal, string(key))
}

func setAuthFieldInEncodedTextFile(activeProfile string, key authFieldKey, value string) error {
	return updateEncodedTextFile(activeProfile, map[authFieldKey]string{key: value}, nil)
}

func textFilePath(profile string) string {
	return filepath.Join(config.GetProfileFolderPath(profile), textFileName)
}

// updateEncodedTextFile changes the fallback file under its lock and replaces it
// as a whole: commands running at the same time neither lose each other's fields
// nor read half a file. The file is created for the first field and removed with
// the last one.
func updateEncodedTextFile(profile string, set map[authFieldKey]string, remove []authFieldKey) error {
	path := textFilePath(profile)

	if len(set) == 0 {
		_, err := os.Stat(path)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
	}

	err := os.MkdirAll(filepath.Dir(path), 0o750)
	if err != nil {
		return fmt.Errorf("create file dir: %w", err)
	}

	defer lockTextFile(profile, true)()

	// Nothing can be read from a damaged file any more, so it is replaced: it
	// must not stand in the way of a new activation or a logout.
	content, err := readEncodedTextFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, errDamagedTextFile) {
		return err
	}

	if content == nil {
		content = map[authFieldKey]string{}
	}

	for _, key := range remove {
		delete(content, key)
	}

	maps.Copy(content, set)

	if len(content) == 0 {
		err = removeOrEmpty(path)
		if err != nil {
			return fmt.Errorf("remove empty encoded text file: %w", err)
		}

		return nil
	}

	contentBytes, err := json.Marshal(content)
	if err != nil {
		return fmt.Errorf("marshal file: %w", err)
	}

	err = fileutils.WriteFileAtomic(path, []byte(base64.StdEncoding.EncodeToString(contentBytes)), 0o600)
	if err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	return nil
}

func readEncodedTextFile(path string) (map[authFieldKey]string, error) {
	contentEncoded, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	content := map[authFieldKey]string{}

	// Emptied by removeOrEmpty.
	if len(contentEncoded) == 0 {
		return content, nil
	}

	contentBytes, err := base64.StdEncoding.DecodeString(string(contentEncoded))
	if err != nil {
		return nil, fmt.Errorf("%w: decode %s: %w", errDamagedTextFile, path, err)
	}

	err = json.Unmarshal(contentBytes, &content)
	if err != nil {
		return nil, fmt.Errorf("%w: unmarshal %s: %w", errDamagedTextFile, path, err)
	}

	return content, nil
}

// lockTextFile waits for the lock of the profile's fallback file and returns the
// function that releases it. Without a lock (a read-only folder, a file system
// that has none) the caller goes on: the file is still only replaced as a whole.
func lockTextFile(profile string, exclusive bool) (unlock func()) {
	path := filepath.Join(config.GetProfileFolderPath(profile), lockFileName)

	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return func() {}
	}

	// Closing the file releases the lock, also when the process dies.
	_ = lockFile(f, exclusive)

	return func() { _ = f.Close() }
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

// getAuthFieldWithProfile reads the fallback file first: a field is only in it
// when the keyring did not take the latest value, so a value in the keyring is
// older.
func getAuthFieldWithProfile(profile string, key authFieldKey) (string, error) {
	value, errFile := getAuthFieldFromEncodedTextFile(profile, key)
	if errFile == nil {
		return value, nil
	}

	value, errKeyring := getAuthFieldFromKeyring(profile, key)
	if errKeyring != nil {
		if !isNotInKeyring(errKeyring) {
			errKeyring = &pkgErrors.KeyringUnavailableError{Err: errKeyring}
		}

		return "", fmt.Errorf("read from encoded file: %w, read from keyring: %w", errFile, errKeyring)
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
	path := textFilePath(activeProfile)

	_, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}

	defer lockTextFile(activeProfile, false)()

	content, err := readEncodedTextFile(path)
	if err != nil {
		return "", err
	}

	value, ok := content[key]
	if !ok {
		return "", errValueNotFound
	}

	return value, nil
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

// LogoutUser removes the active profile's credentials. A KeyringCleanupError
// means that the fallback file is gone, but the keyring may still have the key.
func LogoutUser() error {
	activeProfile, err := config.GetProfile()
	if err != nil {
		return fmt.Errorf("get profile: %w", err)
	}

	return deleteAllAuthFields(activeProfile)
}

// DeleteProfileAuth removes the credentials of a profile, like LogoutUser.
func DeleteProfileAuth(profile string) error {
	err := config.ValidateProfile(profile)
	if err != nil {
		return fmt.Errorf("validate profile: %w", err)
	}

	if profile == config.DefaultProfileName {
		return &pkgErrors.DeleteDefaultProfile{DefaultProfile: config.DefaultProfileName}
	}

	return deleteAllAuthFields(profile)
}

// deleteAllAuthFields removes the credentials from both places, also when one of
// them fails.
func deleteAllAuthFields(profile string) error {
	keyInFile, errFile := removeTextFile(profile)

	var errKeyring error

	for _, key := range authFieldKeys {
		err := deleteAuthFieldInKeyring(profile, key)
		if err != nil && !isNotInKeyring(err) && errKeyring == nil {
			errKeyring = err
		}
	}

	if errKeyring != nil {
		errKeyring = &pkgErrors.KeyringCleanupError{Err: errKeyring, RemovedFromFile: keyInFile && errFile == nil}
	}

	if errFile != nil {
		errFile = fmt.Errorf("remove auth storage file: %w", errFile)
	}

	// Not wrapped together: a caller may take a KeyringCleanupError as a warning,
	// but not that the file is still there.
	if errFile != nil && errKeyring != nil {
		return fmt.Errorf("%w; %s", errFile, errKeyring.Error())
	}

	return errors.Join(errFile, errKeyring)
}

// removeTextFile removes the fallback file and reports whether it held the key.
// The lock keeps a command that is just caching a token from writing the file
// back.
func removeTextFile(profile string) (keyInFile bool, err error) {
	path := textFilePath(profile)

	// A copy of the content is left when a command was killed while it wrote.
	// The file can be a symbolic link: the content is where it points.
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		target = path
	}

	leftovers, err := filepath.Glob(target + ".*" + fileutils.TemporarySuffix)
	if err != nil {
		return false, fmt.Errorf("find temporary files: %w", err)
	}

	_, err = os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) && len(leftovers) == 0 {
		return false, nil
	}

	defer lockTextFile(profile, true)()

	content, _ := readEncodedTextFile(target) //nolint:errcheck // a damaged file holds no key
	_, keyInFile = content[API_KEY]

	for _, file := range append(leftovers, path) {
		err := removeOrEmpty(file)
		if err != nil {
			return keyInFile, err
		}
	}

	return keyInFile, nil
}

// removeOrEmpty removes a file with credentials, or empties it where it cannot be
// removed: mounted on its own, or in a read-only folder. For a symbolic link that
// is the file it points to.
func removeOrEmpty(path string) error {
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		target = path
	}

	err = os.Remove(target)
	if err != nil && !errors.Is(err, fs.ErrNotExist) && os.Truncate(target, 0) != nil {
		return err
	}

	if target != path {
		_ = os.Remove(path) // a link to nothing, or to an empty file
	}

	return nil
}

// isNotInKeyring: the keyring answered that it does not have the field, or this
// platform has no keyring. Any other error leaves open what it holds.
func isNotInKeyring(err error) bool {
	return errors.Is(err, keyring.ErrNotFound) || errors.Is(err, keyring.ErrUnsupportedPlatform)
}
