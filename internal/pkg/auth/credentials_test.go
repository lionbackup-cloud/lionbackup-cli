package auth

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	pkgErrors "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/fileutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
)

var errLockedKeyring = errors.New("failed to unlock correct collection '/org/freedesktop/secrets/collection/login'")

// setupStorage gives a test a configuration folder of its own and no
// credentials in the environment.
func setupStorage(t *testing.T) *print.Printer {
	t.Helper()
	t.Setenv(envAPIKeyName, "")
	t.Setenv(envAccessTokenName, "")
	t.Setenv(config.ProfileEnvVar, config.DefaultProfileName)

	before := config.GetProfileFolderPath(config.DefaultProfileName)

	config.SetDefaultConfigFolderPath(t.TempDir())
	t.Cleanup(func() {
		config.SetDefaultConfigFolderPath(before)
		keyring.MockInit()
	})

	return print.NewPrinter(strings.NewReader(""), &strings.Builder{}, &strings.Builder{})
}

func storedKeyring(t *testing.T, fields map[authFieldKey]string) {
	t.Helper()
	keyring.MockInit()

	for key, value := range fields {
		if err := setAuthFieldInKeyring(config.DefaultProfileName, key, value); err != nil {
			t.Fatalf("set %q in the keyring: %v", key, err)
		}
	}
}

func damageFile(t *testing.T) string {
	t.Helper()

	path := textFilePath(config.DefaultProfileName)
	if err := os.WriteFile(path, []byte("bm90IGpzb24"), 0o600); err != nil {
		t.Fatalf("write damaged file: %v", err)
	}

	return path
}

// The key activated last wins, also when an older one is still in a keyring
// that was out of reach then.
func TestLastActivatedKeyWins(t *testing.T) {
	p := setupStorage(t)

	keyring.MockInitWithError(errLockedKeyring)

	if err := ActivateServiceAccount("KEY-B", "sa-b", "b@example.test"); err != nil {
		t.Fatalf("activate: %v", err)
	}

	storedKeyring(t, map[authFieldKey]string{authFlowType: string(AUTH_FLOW_SERVICE_ACCOUNT_KEY), API_KEY: "KEY-A"})

	creds, err := GetCredentials(p)
	if err != nil {
		t.Fatalf("get credentials: %v", err)
	}

	if creds.APIKey != "KEY-B" {
		t.Errorf("got the key %q, want the one activated last", creds.APIKey)
	}
}

func TestLogoutReportsKeyLeftInKeyring(t *testing.T) {
	tests := []struct {
		description     string
		keyInFile       bool
		keyringErr      error
		wantErr         bool
		wantFileRemoved bool
	}{
		{description: "keyring locked, nothing in the file", keyringErr: errLockedKeyring, wantErr: true},
		{description: "keyring locked, key in the file", keyInFile: true, keyringErr: errLockedKeyring, wantErr: true, wantFileRemoved: true},
		{description: "no keyring on this platform", keyringErr: keyring.ErrUnsupportedPlatform},
		{description: "nothing stored"},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			setupStorage(t)

			if tt.keyringErr != nil {
				keyring.MockInitWithError(tt.keyringErr)
			} else {
				keyring.MockInit()
			}

			if tt.keyInFile {
				if err := setAuthFieldInEncodedTextFile(config.DefaultProfileName, API_KEY, "KEY"); err != nil {
					t.Fatalf("set key: %v", err)
				}
			}

			err := LogoutUser()
			if (err != nil) != tt.wantErr {
				t.Fatalf("LogoutUser() error = %v, wantErr %v", err, tt.wantErr)
			}

			if _, statErr := os.Stat(textFilePath(config.DefaultProfileName)); !os.IsNotExist(statErr) {
				t.Errorf("the fallback file is still there")
			}

			if !tt.wantErr {
				return
			}

			var cleanupErr *pkgErrors.KeyringCleanupError
			if !errors.As(err, &cleanupErr) {
				t.Fatalf("got %T, want a KeyringCleanupError", err)
			}

			if cleanupErr.RemovedFromFile != tt.wantFileRemoved {
				t.Errorf("RemovedFromFile = %v, want %v", cleanupErr.RemovedFromFile, tt.wantFileRemoved)
			}
		})
	}
}

func TestGetCredentialsNamesTheReason(t *testing.T) {
	t.Run("nothing stored", func(t *testing.T) {
		p := setupStorage(t)

		keyring.MockInit()

		_, err := GetCredentials(p)
		if !errors.Is(err, ErrNotAuthenticated) {
			t.Errorf("got %v, want ErrNotAuthenticated", err)
		}
	})

	t.Run("locked keyring", func(t *testing.T) {
		p := setupStorage(t)

		keyring.MockInitWithError(errLockedKeyring)

		_, err := GetCredentials(p)
		if errors.Is(err, ErrNotAuthenticated) || !errors.Is(err, errLockedKeyring) {
			t.Fatalf("got %v, want the keyring's error", err)
		}

		if !strings.Contains(err.Error(), "unlock the keyring") || !strings.Contains(err.Error(), envAPIKeyName) {
			t.Errorf("the error does not name the ways out: %v", err)
		}
	})

	t.Run("damaged file", func(t *testing.T) {
		p := setupStorage(t)

		keyring.MockInit()

		path := damageFile(t)

		_, err := GetCredentials(p)
		if errors.Is(err, ErrNotAuthenticated) || err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("got %v, want an error naming %s", err, path)
		}
	})
}

func TestDamagedFileBlocksNothing(t *testing.T) {
	for _, keyringErr := range []error{nil, errLockedKeyring} {
		t.Run(fmt.Sprintf("activation, keyring error %v", keyringErr), func(t *testing.T) {
			p := setupStorage(t)

			if keyringErr != nil {
				keyring.MockInitWithError(keyringErr)
			} else {
				keyring.MockInit()
			}

			damageFile(t)

			if err := ActivateServiceAccount("KEY", "sa", "a@example.test"); err != nil {
				t.Fatalf("activate: %v", err)
			}

			creds, err := GetCredentials(p)
			if err != nil || creds.APIKey != "KEY" {
				t.Errorf("got %+v, %v after the activation", creds, err)
			}
		})
	}

	t.Run("logout", func(t *testing.T) {
		setupStorage(t)
		keyring.MockInit()

		path := damageFile(t)

		if err := LogoutUser(); err != nil {
			t.Fatalf("logout: %v", err)
		}

		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("the damaged file is still there")
		}
	})
}

// Commands running at the same time must neither damage the fallback file nor
// lose each other's fields.
func TestParallelWritesKeepTheFile(t *testing.T) {
	setupStorage(t)
	keyring.MockInitWithError(errLockedKeyring)

	profile := config.DefaultProfileName
	if err := setAuthFieldInEncodedTextFile(profile, API_KEY, "KEY"); err != nil {
		t.Fatalf("set key: %v", err)
	}

	const writers, rounds = 4, 50

	var wg sync.WaitGroup
	for w := range writers {
		wg.Go(func() {
			own := authFieldKey(fmt.Sprintf("writer-%d", w))

			for i := range rounds {
				value := fmt.Sprintf("%d-%s", i, strings.Repeat("x", 50*(1+20*w)))
				if err := setAuthFieldInEncodedTextFile(profile, own, value); err != nil {
					t.Errorf("write: %v", err)
				}

				if got, err := getAuthFieldFromEncodedTextFile(profile, own); err != nil || got != value {
					t.Errorf("writer %d, round %d: own value lost (%v)", w, i, err)
				}

				if got, err := getAuthFieldFromEncodedTextFile(profile, API_KEY); err != nil || got != "KEY" {
					t.Errorf("writer %d, round %d: the key is gone (%v)", w, i, err)
				}
			}
		})
	}

	wg.Wait()

	left, err := filepath.Glob(filepath.Join(config.GetProfileFolderPath(profile), "*.tmp"))
	if err != nil || len(left) != 0 {
		t.Errorf("temporary files left behind: %v (%v)", left, err)
	}
}

func TestTokenCacheIsBoundToEndpointAndKey(t *testing.T) {
	const prod, dev = "https://prod.example.test/token/", "https://dev.example.test/token/"

	p := setupStorage(t)

	keyring.MockInit()

	until := time.Now().Add(15 * time.Minute).Truncate(time.Second)
	TokenCache(p, prod, "KEY-A").Store("jwt-a", until)

	token, gotUntil := TokenCache(p, prod, "KEY-A").Load()
	if token != "jwt-a" || !gotUntil.Equal(until) {
		t.Errorf("got %q until %v, want the stored token", token, gotUntil)
	}

	if token, _ := TokenCache(p, dev, "KEY-A").Load(); token != "" {
		t.Errorf("the token was offered to another token endpoint")
	}

	if token, _ := TokenCache(p, prod, "KEY-B").Load(); token != "" {
		t.Errorf("the token was offered to another key")
	}

	// What 0.1.1 stored has no binding and is ignored.
	storedKeyring(t, map[authFieldKey]string{ACCESS_TOKEN: "jwt-old", ACCESS_TOKEN_EXPIRES_AT_UNIX: fmt.Sprint(until.Unix())})

	if token, _ := TokenCache(p, prod, "KEY-A").Load(); token != "" {
		t.Errorf("got the unbound token %q", token)
	}
}

func TestLogoutLeavesNoCopyOfTheKey(t *testing.T) {
	const profile = config.DefaultProfileName

	t.Run("symbolic link", func(t *testing.T) {
		setupStorage(t)
		keyring.MockInitWithError(errLockedKeyring)

		elsewhere := filepath.Join(t.TempDir(), "credentials")
		if err := os.WriteFile(elsewhere, nil, 0o600); err != nil {
			t.Fatal(err)
		}

		if err := os.Symlink(elsewhere, textFilePath(profile)); err != nil {
			t.Skipf("no symbolic links here: %v", err)
		}

		if err := setAuthFieldInEncodedTextFile(profile, API_KEY, "KEY"); err != nil {
			t.Fatal(err)
		}

		if info, err := os.Stat(elsewhere); err != nil || info.Size() == 0 {
			t.Fatalf("the key was not written through the link: %v", err)
		}

		_ = LogoutUser()

		for _, path := range []string{elsewhere, textFilePath(profile)} {
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				t.Errorf("%s is still there", path)
			}
		}
	})

	t.Run("copy of a killed command", func(t *testing.T) {
		setupStorage(t)
		keyring.MockInit()

		left := textFilePath(profile) + ".123456" + fileutils.TemporarySuffix
		if err := os.WriteFile(left, []byte("KEY"), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := LogoutUser(); err != nil {
			t.Fatal(err)
		}

		if _, err := os.Stat(left); !os.IsNotExist(err) {
			t.Error("the copy is still there")
		}
	})

	t.Run("folder that is not writable", func(t *testing.T) {
		if runtime.GOOS == "windows" || os.Geteuid() == 0 {
			t.Skip("permissions do not apply")
		}

		setupStorage(t)
		storedKeyring(t, map[authFieldKey]string{API_KEY: "KEY-A"})

		if err := setAuthFieldInEncodedTextFile(profile, API_KEY, "KEY-B"); err != nil {
			t.Fatal(err)
		}

		folder := config.GetProfileFolderPath(profile)
		if err := os.Chmod(folder, 0o500); err != nil { //nolint:gosec // the case under test
			t.Fatal(err)
		}

		t.Cleanup(func() { _ = os.Chmod(folder, 0o700) }) //nolint:gosec // see above

		if err := LogoutUser(); err != nil {
			t.Errorf("logout: %v", err)
		}

		if key, err := GetAuthField(API_KEY); err == nil {
			t.Errorf("the key %q is still there", key)
		}

		// Neither writable nor removable: an error, but the keyring is cleared.
		storedKeyring(t, map[authFieldKey]string{API_KEY: "KEY-A"})

		if err := os.Chmod(textFilePath(profile), 0o400); err != nil {
			t.Fatal(err)
		}

		if err := LogoutUser(); err == nil {
			t.Error("no error although the file could not be cleared")
		}

		if _, err := getAuthFieldFromKeyring(profile, API_KEY); err == nil {
			t.Error("the key is still in the keyring")
		}

		keyring.MockInitWithError(errLockedKeyring)

		var cleanupErr *pkgErrors.KeyringCleanupError
		if err := LogoutUser(); err == nil || errors.As(err, &cleanupErr) || !strings.Contains(err.Error(), errLockedKeyring.Error()) {
			t.Errorf("got %v, want an error about both that is no KeyringCleanupError", err)
		}
	})
}

// A command that caches its token while another one logs out must not write the
// key back.
func TestLogoutIsNotUndoneByAParallelCommand(t *testing.T) {
	setupStorage(t)
	keyring.MockInitWithError(errLockedKeyring)

	profile := config.DefaultProfileName

	for round := range 100 {
		if err := setAuthFieldInEncodedTextFile(profile, API_KEY, "KEY"); err != nil {
			t.Fatal(err)
		}

		var wg sync.WaitGroup

		for range 3 {
			wg.Go(func() { _ = setAuthFieldInEncodedTextFile(profile, ACCESS_TOKEN, "jwt") })
		}

		_ = LogoutUser()

		wg.Wait()

		if _, err := getAuthFieldFromEncodedTextFile(profile, API_KEY); err == nil {
			t.Fatalf("round %d: the key is back", round)
		}

		_ = os.Remove(textFilePath(profile))
	}
}
