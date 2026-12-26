package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
)

func storedConfig(t *testing.T) string {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join(config.GetProfileFolderPath(config.DefaultProfileName), "cli-config.json"))
	if os.IsNotExist(err) {
		return ""
	}

	if err != nil {
		t.Fatal(err)
	}

	return string(raw)
}

func TestConfigSetStoresOnlyItsFlags(t *testing.T) {
	const projectID = "3f0c3a52-6d0f-4c0e-9a55-0f9f1c2d3e4f"

	t.Setenv("LIONBACKUP_ASSUME_YES", "true")
	t.Setenv("LIONBACKUP_API_CUSTOM_ENDPOINT", "https://api.dev.lionbackup.cloud/api/v1")

	params, ok := execute(t, "config", "set", "--project-id", projectID)
	if !ok {
		t.Fatalf("config set failed: %s", params.Err)
	}

	stored := storedConfig(t)
	if !strings.Contains(stored, projectID) {
		t.Errorf("the project ID is missing: %s", stored)
	}

	for _, key := range config.ConfigKeys {
		if key != config.ProjectIdKey && strings.Contains(stored, key) {
			t.Errorf("%s was stored without its flag: %s", key, stored)
		}
	}

	if strings.Contains(params.Err.String(), "asks for confirmation") {
		t.Errorf("unexpected warning: %s", params.Err)
	}
}

func TestConfigSetWarnsWhenItSwitchesConfirmationsOff(t *testing.T) {
	params, ok := execute(t, "config", "set", "-y")
	if !ok {
		t.Fatalf("config set failed: %s", params.Err)
	}

	if stored := storedConfig(t); !strings.Contains(stored, `"assume_yes": true`) {
		t.Errorf("assume_yes is not stored: %s", stored)
	}

	if got := params.Err.String(); !strings.Contains(got, "config unset --assume-yes") {
		t.Errorf("no warning: %q", got)
	}
}

func TestInvalidSettingFromTheEnvironment(t *testing.T) {
	tests := []struct {
		description string
		variable    string
		value       string
		args        []string
		wantOK      bool
		wantNamed   bool
	}{
		{description: "output format", variable: "LIONBACKUP_OUTPUT_FORMAT", value: "xml", args: []string{"zone", "list"}, wantNamed: true},
		{description: "verbosity", variable: "LIONBACKUP_VERBOSITY", value: "loud", args: []string{"zone", "list"}, wantNamed: true},
		{description: "config still works", variable: "LIONBACKUP_VERBOSITY", value: "loud", args: []string{"config", "unset", "--verbosity"}, wantOK: true, wantNamed: true},
		{description: "version still works", variable: "LIONBACKUP_OUTPUT_FORMAT", value: "xml", args: []string{"--version"}, wantOK: true, wantNamed: true},
		{description: "completion still works", variable: "LIONBACKUP_OUTPUT_FORMAT", value: "xml", args: []string{"completion", "bash"}, wantOK: true, wantNamed: true},
		{description: "completing still works", variable: "LIONBACKUP_OUTPUT_FORMAT", value: "xml", args: []string{"__complete", "zone", ""}, wantOK: true, wantNamed: true},
		{description: "help still works", variable: "LIONBACKUP_OUTPUT_FORMAT", value: "xml", args: []string{"help", "zone"}, wantOK: true, wantNamed: true},
		{description: "logout still works", variable: "LIONBACKUP_VERBOSITY", value: "loud", args: []string{"auth", "logout"}, wantOK: true, wantNamed: true},
		{description: "login needs valid settings", variable: "LIONBACKUP_VERBOSITY", value: "loud", args: []string{"auth", "whoami"}, wantNamed: true},
		{description: "a flag wins", variable: "LIONBACKUP_OUTPUT_FORMAT", value: "xml", args: []string{"config", "list", "-o", "json"}, wantOK: true},
		{description: "case does not matter", variable: "LIONBACKUP_OUTPUT_FORMAT", value: "JSON", args: []string{"config", "list"}, wantOK: true},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			t.Setenv(tt.variable, tt.value)

			params, ok := execute(t, tt.args...)
			if ok != tt.wantOK {
				t.Fatalf("success = %v, want %v: %s", ok, tt.wantOK, params.Err)
			}

			if named := strings.Contains(params.Err.String(), tt.variable); named != tt.wantNamed {
				t.Errorf("%s named = %v, want %v: %s", tt.variable, named, tt.wantNamed, params.Err)
			}

			if tt.value == "JSON" && !strings.HasPrefix(params.Out.String(), "{") {
				t.Errorf("got no JSON: %s", params.Out)
			}
		})
	}
}
