package describe

import (
	"testing"

	"github.com/google/uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

var testProjectId = uuid.NewString()

func TestParseInput(t *testing.T) {
	tests := []struct {
		description   string
		argValues     []string
		flagValues    map[string]string
		isValid       bool
		expectedModel *inputModel
	}{
		{
			description: "base",
			flagValues:  map[string]string{globalflags.ProjectIdFlag: testProjectId},
			isValid:     true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{ProjectId: testProjectId, Verbosity: globalflags.VerbosityDefault},
			},
		},
		{
			description: "project id missing",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "project id invalid",
			flagValues:  map[string]string{globalflags.ProjectIdFlag: "invalid-uuid"},
			isValid:     false,
		},
		{
			description: "argument given",
			argValues:   []string{testProjectId},
			flagValues:  map[string]string{globalflags.ProjectIdFlag: testProjectId},
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}

func TestFormatNetworks(t *testing.T) {
	got := formatNetworks([]sdk.AllowlistNetwork{
		{Network: "198.51.100.0/24", Description: utils.Ptr("Office")},
		{Network: "203.0.113.7/32"},
	})

	want := "198.51.100.0/24 (Office)\n203.0.113.7/32"
	if got != want {
		t.Errorf("formatNetworks() = %q, want %q", got, want)
	}
}

func TestOutputResult(t *testing.T) {
	allowlist := &sdk.Allowlist{
		Enforced: true,
		Networks: []sdk.AllowlistNetwork{
			{Network: "198.51.100.0/24", Description: utils.Ptr("Office")},
			{Network: "203.0.113.7/32"},
		},
		Revision:  4,
		ZoneReady: utils.Ptr(true),
		UpdatedAt: utils.Ptr("2026-12-19T10:15:02Z"),
	}

	tests := []struct {
		description  string
		outputFormat string
		allowlist    *sdk.Allowlist
		wantErr      bool
	}{
		{description: "nil response", wantErr: true},
		{description: "never set up", allowlist: &sdk.Allowlist{Networks: []sdk.AllowlistNetwork{}}},
		{description: "base", allowlist: allowlist},
		{description: "json", outputFormat: print.JSONOutputFormat, allowlist: allowlist},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.outputFormat, tt.allowlist)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
