package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestUpdate(t *testing.T) {
	tests := []struct {
		description string
		stored      string
		set         map[string]any
		unset       []string
		expected    map[string]any
		wantErr     bool
	}{
		{
			description: "first setting, no file and no folder yet",
			set:         map[string]any{ProjectIdKey: "xxx"},
			expected:    map[string]any{ProjectIdKey: "xxx"},
		},
		{
			description: "other settings stay",
			stored:      `{"project_id": "xxx", "own_note": "kept"}`,
			set:         map[string]any{AsyncKey: true},
			expected:    map[string]any{ProjectIdKey: "xxx", "own_note": "kept", AsyncKey: true},
		},
		{
			description: "a key written in capitals is the same setting",
			stored:      `{"Project_ID": "old"}`,
			set:         map[string]any{ProjectIdKey: "new"},
			expected:    map[string]any{ProjectIdKey: "new"},
		},
		{
			description: "unset",
			stored:      `{"project_id": "xxx", "assume_yes": true}`,
			unset:       []string{AssumeYesKey, VerbosityKey},
			expected:    map[string]any{ProjectIdKey: "xxx"},
		},
		{
			description: "a file that is no JSON is left alone",
			stored:      `{`,
			set:         map[string]any{ProjectIdKey: "xxx"},
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			t.Setenv("LIONBACKUP_ASSUME_YES", "true")
			t.Setenv("LIONBACKUP_OUTPUT_FORMAT", "json")

			before := configFolderPath
			configFolderPath = filepath.Join(t.TempDir(), "new-folder")

			t.Cleanup(func() { configFolderPath = before })

			path := getConfigFilePath(configFolderPath)

			if tt.stored != "" {
				if err := os.MkdirAll(configFolderPath, 0o750); err != nil {
					t.Fatal(err)
				}

				if err := os.WriteFile(path, []byte(tt.stored), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			err := Update(tt.set, tt.unset)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Update() error = %v, wantErr %v", err, tt.wantErr)
			}

			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			if tt.wantErr {
				if string(raw) != tt.stored {
					t.Errorf("the file changed to %s", raw)
				}

				return
			}

			var got map[string]any
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}

			if diff := cmp.Diff(got, tt.expected); diff != "" {
				t.Errorf("Data does not match: %s", diff)
			}
		})
	}
}

func TestGetInitialConfigDir(t *testing.T) {
	tests := []struct {
		description string
	}{
		{
			description: "base",
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			actual := getInitialConfigDir()

			userConfig, err := os.UserConfigDir()
			if err != nil {
				t.Fatalf("expected error to be nil, got %v", err)
			}

			expected := filepath.Join(userConfig, "lionbackup-cli")
			if actual != expected {
				t.Fatalf("expected %s, got %s", expected, actual)
			}
		})
	}
}

func TestGetInitialProfileFilePath(t *testing.T) {
	tests := []struct {
		description      string
		configFolderPath string
	}{
		{
			description:      "base",
			configFolderPath: getInitialConfigDir(),
		},
		{
			description:      "empty config folder path",
			configFolderPath: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			configFolderPath = getInitialConfigDir()

			actual := getInitialProfileFilePath()

			expected := filepath.Join(configFolderPath, fmt.Sprintf("%s.%s", profileFileName, profileFileExtension))
			if actual != expected {
				t.Fatalf("expected %s, got %s", expected, actual)
			}
		})
	}
}
