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

var testOrganizationId = uuid.NewString()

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
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
				OrganizationId:  testOrganizationId,
			},
		},
		{
			description: "no values",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "organization id invalid",
			flagValues:  map[string]string{organizationIdFlag: "invalid-uuid"},
			isValid:     false,
		},
		{
			description: "argument given",
			argValues:   []string{testOrganizationId},
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description  string
		outputFormat string
		allowlist    *sdk.Allowlist
		wantErr      bool
	}{
		{
			description: "nil response",
			wantErr:     true,
		},
		{
			description: "never set up",
			allowlist:   &sdk.Allowlist{Networks: []sdk.AllowlistNetwork{}},
		},
		{
			description: "enforced",
			allowlist: &sdk.Allowlist{
				Enforced: true,
				Revision: 3,
				Networks: []sdk.AllowlistNetwork{
					{Network: "198.51.100.0/24", Description: utils.Ptr("Office")},
					{Network: "2001:db8:100::/48"},
				},
				UpdatedAt: utils.Ptr("2026-12-19T10:15:02Z"),
			},
		},
		{
			description:  "json",
			outputFormat: print.JSONOutputFormat,
			allowlist:    &sdk.Allowlist{Revision: 1},
		},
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
