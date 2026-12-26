package config

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
)

//go:embed template/test_profile.json
var templateConfig string

func TestValidateProfile(t *testing.T) {
	tests := []struct {
		description string
		profile     string
		isValid     bool
	}{
		{
			description: "valid profile with letters",
			profile:     "myprofile",
			isValid:     true,
		},
		{
			description: "valid with letters and hyphen",
			profile:     "my-profile",
			isValid:     true,
		},
		{
			description: "valid with letters, numbers, and hyphen",
			profile:     "my-profile-123",
			isValid:     true,
		},
		{
			description: "valid with letters, numbers, and ending with hyphen",
			profile:     "my-profile123-",
			isValid:     true,
		},
		{
			description: "valid with one letter",
			profile:     "a",
			isValid:     true,
		},
		{
			description: "invalid empty",
			profile:     "",
			isValid:     false,
		},
		{
			description: "invalid with special characters",
			profile:     "my_profile",
			isValid:     false,
		},
		{
			description: "invalid with spaces",
			profile:     "my profile",
			isValid:     false,
		},
		{
			description: "invalid starting with -",
			profile:     "-my-profile",
			isValid:     false,
		},
		{
			description: "invalid profile with uppercase letters",
			profile:     "myProfile",
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := ValidateProfile(tt.profile)
			if tt.isValid && err != nil {
				t.Errorf("expected profile to be valid but got error: %v", err)
			}

			if !tt.isValid && err == nil {
				t.Errorf("expected profile to be invalid but got no error")
			}
		})
	}
}

func TestGetProfileFolderPath(t *testing.T) {
	tests := []struct {
		description               string
		defaultConfigFolderNotSet bool
		profile                   string
		expected                  string
	}{
		{
			description: "default profile",
			profile:     DefaultProfileName,
			expected:    getInitialConfigDir(),
		},
		{
			description:               "default profile, default config folder not set",
			defaultConfigFolderNotSet: true,
			profile:                   DefaultProfileName,
			expected:                  getInitialConfigDir(),
		},
		{
			description: "custom profile",
			profile:     "my-profile",
			expected:    filepath.Join(getInitialConfigDir(), profileRootFolder, "my-profile"),
		},
		{
			description:               "custom profile, default config folder not set",
			defaultConfigFolderNotSet: true,
			profile:                   "my-profile",
			expected:                  filepath.Join(getInitialConfigDir(), profileRootFolder, "my-profile"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			defaultConfigFolderPath = getInitialConfigDir()
			if tt.defaultConfigFolderNotSet {
				defaultConfigFolderPath = ""
			}

			actual := GetProfileFolderPath(tt.profile)
			if actual != tt.expected {
				t.Errorf("expected profile folder path to be %q but got %q", tt.expected, actual)
			}
		})
	}
}

func TestImportProfile(t *testing.T) {
	tests := []struct {
		description string
		profile     string
		config      string
		setAsActive bool
		isValid     bool
	}{
		{
			description: "valid profile",
			profile:     "profile-name",
			config:      templateConfig,
			setAsActive: false,
			isValid:     true,
		},
		{
			description: "invalid profile name",
			profile:     "invalid-profile-&",
			config:      templateConfig,
			setAsActive: false,
			isValid:     false,
		},
		{
			description: "invalid config",
			profile:     "my-profile",
			config:      `{ "invalid": "json }`,
			setAsActive: false,
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()

			err := ImportProfile(params.Printer, tt.profile, tt.config, tt.setAsActive)
			if err != nil {
				if !tt.isValid {
					return
				}

				t.Fatalf("profile should be valid but got error: %v\n", err)
			}

			if !tt.isValid {
				t.Fatalf("profile should be invalid but got no error\n")
			}
		})

		t.Cleanup(func() {
			params := testparams.NewTestParams()

			err := DeleteProfile(params.Printer, tt.profile)
			if err != nil {
				if !tt.isValid {
					return
				}

				fmt.Printf("could not clean up imported profile: %v\n", err)
			}
		})
	}
}

func TestExportProfile(t *testing.T) {
	// Create directory where the export configs should be stored
	testDir, err := os.MkdirTemp(os.TempDir(), "lionbackup-cli-test")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		func(path string) {
			err := os.RemoveAll(path)
			if err != nil {
				fmt.Printf("could not clean up temp dir: %v\n", err)
			}
		}(testDir)
	})

	// Create test config directory
	testConfigFolderPath := filepath.Join(testDir, "config")
	initConfig(testConfigFolderPath)

	err = Update(map[string]any{ProjectIdKey: "xxx"}, nil)
	if err != nil {
		t.Fatalf("could not write profile, %v", err)
	}

	// Create prerequisite profile
	params := testparams.NewTestParams()
	profileName := "export-profile-test"

	err = CreateProfile(params.Printer, profileName, true, false, false)
	if err != nil {
		t.Fatalf("could not create prerequisite profile, %v", err)
	}

	t.Cleanup(func() {
		func(p *print.Printer, profile string) {
			err := DeleteProfile(p, profile)
			if err != nil {
				fmt.Printf("could not clean up prerequisite profile %q, %v", profileName, err)
			}
		}(params.Printer, profileName)
	})

	tests := []struct {
		description string
		profile     string
		filePath    string
		isValid     bool
	}{
		{
			description: "valid profile",
			profile:     profileName,
			filePath:    filepath.Join(testDir, fmt.Sprintf("custom-name.%s", configFileExtension)),
			isValid:     true,
		},
		{
			description: "invalid profile",
			profile:     "invalid-my-profile",
			isValid:     false,
		},
		{
			description: "not existing path",
			profile:     profileName,
			filePath:    filepath.Join(testDir, "invalid", "path", fmt.Sprintf("custom-name.%s", configFileExtension)),
			isValid:     false,
		},
		{
			description: "export without file extension",
			profile:     profileName,
			filePath:    filepath.Join(testDir, "file-without-extension"),
			isValid:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := ExportProfile(params.Printer, tt.profile, tt.filePath)
			if err != nil {
				if !tt.isValid {
					return
				}

				t.Fatalf("export should be valid but got error: %v\n", err)
			}

			if !tt.isValid {
				t.Fatalf("export should be invalid but got no error\n")
			}
		})
	}
}

// setupProfiles starts in a configuration folder of its own with two profiles,
// neither of them active.
func setupProfiles(t *testing.T) *print.Printer {
	t.Helper()
	t.Setenv(ProfileEnvVar, "")

	beforeDefault, beforeFolder, beforeFile := defaultConfigFolderPath, configFolderPath, profileFilePath

	t.Cleanup(func() {
		viper.Reset()

		defaultConfigFolderPath, configFolderPath, profileFilePath = beforeDefault, beforeFolder, beforeFile
	})

	viper.Reset()
	initConfig(t.TempDir())

	p := testparams.NewTestParams().Printer

	for _, name := range []string{"first", "second"} {
		if err := CreateProfile(p, name, false, false, true); err != nil {
			t.Fatalf("create profile %q: %v", name, err)
		}
	}

	return p
}

func TestDeleteProfileKeepsTheSavedSelection(t *testing.T) {
	tests := []struct {
		description string
		saved       string
		env         string
		deleted     string
		wantActive  string
	}{
		{description: "the selected profile", saved: "first", deleted: "first", wantActive: DefaultProfileName},
		{description: "another profile", saved: "first", deleted: "second", wantActive: "first"},
		{description: "the one from the environment, another one saved", saved: "first", env: "second", deleted: "second", wantActive: "first"},
		{description: "the saved one, another one from the environment", saved: "first", env: "second", deleted: "first", wantActive: DefaultProfileName},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			p := setupProfiles(t)

			if err := SetProfile(p, tt.saved); err != nil {
				t.Fatal(err)
			}

			t.Setenv(ProfileEnvVar, tt.env)

			if err := DeleteProfile(p, tt.deleted); err != nil {
				t.Fatal(err)
			}

			// The next run, without the variable.
			t.Setenv(ProfileEnvVar, "")

			configured, active, _, err := GetConfiguredProfile()
			if err != nil || active != tt.wantActive || configured != active {
				t.Errorf("configured %q, active %q (%v), want %q", configured, active, err, tt.wantActive)
			}
		})
	}
}

func TestEmptyProfileVariableCountsAsNotSet(t *testing.T) {
	p := setupProfiles(t)

	if err := SetProfile(p, "first"); err != nil {
		t.Fatal(err)
	}

	profile, err := GetProfile()
	if err != nil || profile != "first" {
		t.Errorf("got %q, %v, want the saved profile", profile, err)
	}
}

func TestExportProfileWithoutSettings(t *testing.T) {
	p := setupProfiles(t)

	viper.Set(ProjectIdKey, "of-the-active-profile")

	path := filepath.Join(t.TempDir(), "export.json")
	if err := ExportProfile(p, "first", path); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil || strings.TrimSpace(string(raw)) != "{}" {
		t.Errorf("got %s (%v), want an empty object", raw, err)
	}
}
