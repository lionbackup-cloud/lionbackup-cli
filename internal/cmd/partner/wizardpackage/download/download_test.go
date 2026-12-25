package download

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/google/uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

var (
	testOrganizationId = uuid.NewString()
	testProjectId      = uuid.NewString()
)

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
		OrganizationId:  testOrganizationId,
		OperatingSystem: osWindows,
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		description   string
		argValues     []string
		flagValues    map[string]string
		isValid       bool
		expectedModel *inputModel
	}{
		{
			description:   "plain package",
			flagValues:    map[string]string{organizationIdFlag: testOrganizationId, osFlag: "windows"},
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "with output and force",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId, osFlag: "Linux", outputFlag: "w.zip", forceFlag: "true"},
			isValid:     true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.OperatingSystem = osLinux
				model.Output = "w.zip"
				model.Force = true
			}),
		},
		{
			description: "with installation code and project",
			flagValues: map[string]string{
				organizationIdFlag:        testOrganizationId,
				osFlag:                    "Linux",
				globalflags.ProjectIdFlag: testProjectId,
				installCodeFlag:           "@./code.txt",
			},
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.ProjectId = testProjectId
				model.OperatingSystem = osLinux
				model.WithInstallCode = true
			}),
		},
		{
			description: "installation code without os",
			flagValues: map[string]string{
				organizationIdFlag:        testOrganizationId,
				globalflags.ProjectIdFlag: testProjectId,
				installCodeFlag:           "-",
			},
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.ProjectId = testProjectId
				model.OperatingSystem = ""
				model.WithInstallCode = true
			}),
		},
		{
			description: "installation code without project",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId, osFlag: "Linux", installCodeFlag: "@./code.txt"},
			isValid:     false,
		},
		{
			description: "project without installation code",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId, osFlag: "Linux", globalflags.ProjectIdFlag: testProjectId},
			isValid:     false,
		},
		{
			description: "no os and no code",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     false,
		},
		{
			description: "unknown os",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId, osFlag: "macOS"},
			isValid:     false,
		},
		{
			description: "organization id missing",
			flagValues:  map[string]string{osFlag: "Windows"},
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}

func TestResolveInstallCode(t *testing.T) {
	tests := []struct {
		description string
		value       *string
		files       fstest.MapFS
		expected    string
		wantErr     bool
	}{
		{
			description: "unset",
		},
		{
			description: "from a file, trimmed",
			value:       ptr("@code.txt"),
			files:       fstest.MapFS{"code.txt": {Data: []byte("ABCD-EFGH-IJKL-MNOP\n")}},
			expected:    "ABCD-EFGH-IJKL-MNOP",
		},
		{
			description: "empty file",
			value:       ptr("@code.txt"),
			files:       fstest.MapFS{"code.txt": {Data: []byte(" \n")}},
			wantErr:     true,
		},
		{
			description: "missing file",
			value:       ptr("@missing.txt"),
			files:       fstest.MapFS{},
			wantErr:     true,
		},
		{
			description: "literal value",
			value:       ptr("ABCD-EFGH-IJKL-MNOP"),
			files:       fstest.MapFS{},
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()
			params.Fs = tt.files
			cmd := NewCmd(params.CmdParams)

			if tt.value != nil {
				if err := cmd.Flags().Set(installCodeFlag, *tt.value); err != nil {
					t.Fatalf("set flag: %v", err)
				}
			}

			got, err := resolveInstallCode(params.Printer, cmd)
			if (err != nil) != tt.wantErr {
				t.Fatalf("resolveInstallCode() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got != tt.expected {
				t.Fatalf("resolveInstallCode() = %q, want %q", got, tt.expected)
			}

			if err != nil && strings.Contains(err.Error(), "ABCD") {
				t.Fatalf("the error must not echo the code: %v", err)
			}
		})
	}
}

func TestProjectIdOf(t *testing.T) {
	withCode := fixtureInputModel(func(model *inputModel) {
		model.ProjectId = testProjectId
		model.WithInstallCode = true
	})
	if got := projectIdOf(withCode); got != testProjectId {
		t.Errorf("with code: got %q", got)
	}

	configuredOnly := fixtureInputModel(func(model *inputModel) {
		model.ProjectId = testProjectId
	})
	if got := projectIdOf(configuredOnly); got != "" {
		t.Errorf("a configured project must not be sent without a code, got %q", got)
	}
}

func TestWriteResult(t *testing.T) {
	tests := []struct {
		description string
		model       *inputModel
		pkg         *sdk.Download
		existing    string
		wantErr     bool
		wantFile    string
	}{
		{
			description: "nil response",
			model:       fixtureInputModel(),
			wantErr:     true,
		},
		{
			description: "suggested name",
			model:       fixtureInputModel(),
			pkg:         &sdk.Download{Body: []byte("PK"), Filename: "lionbackup-wizard-muster-it-windows.zip"},
			wantFile:    "lionbackup-wizard-muster-it-windows.zip",
		},
		{
			description: "fallback name",
			model:       fixtureInputModel(func(model *inputModel) { model.OperatingSystem = osLinux }),
			pkg:         &sdk.Download{Body: []byte("PK")},
			wantFile:    "lionbackup-wizard-linux.zip",
		},
		{
			description: "fallback name without os",
			model:       fixtureInputModel(func(model *inputModel) { model.OperatingSystem = ""; model.WithInstallCode = true }),
			pkg:         &sdk.Download{Body: []byte("PK"), Filename: "/etc/passwd"},
			wantFile:    "lionbackup-wizard.zip",
		},
		{
			description: "existing file",
			model:       fixtureInputModel(func(model *inputModel) { model.Output = "w.zip" }),
			pkg:         &sdk.Download{Body: []byte("PK")},
			existing:    "w.zip",
			wantErr:     true,
		},
		{
			description: "existing file with force",
			model:       fixtureInputModel(func(model *inputModel) { model.Output = "w.zip"; model.Force = true }),
			pkg:         &sdk.Download{Body: []byte("PK")},
			existing:    "w.zip",
			wantFile:    "w.zip",
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)

			if tt.existing != "" {
				if err := os.WriteFile(filepath.Join(dir, tt.existing), []byte("old"), 0o600); err != nil {
					t.Fatalf("prepare: %v", err)
				}
			}

			params := testparams.NewTestParams()

			err := writeResult(params.Printer, tt.model, tt.pkg)
			if (err != nil) != tt.wantErr {
				t.Fatalf("writeResult() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantFile == "" {
				return
			}

			got, err := os.ReadFile(filepath.Join(dir, tt.wantFile))
			if err != nil {
				t.Fatalf("read %s: %v", tt.wantFile, err)
			}

			if string(got) != "PK" {
				t.Fatalf("content = %q", got)
			}
		})
	}
}

func ptr(s string) *string { return &s }
