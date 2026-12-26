package remove

import (
	"strings"
	"testing"
	"uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
)

var testOrganizationId = uuid.New().String()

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
			description: "unexpected argument",
			argValues:   []string{"x"},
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
		removed      bool
		want         string
	}{
		{description: "removed", removed: true, want: "Removed the logo"},
		{description: "there was none", want: "has no logo"},
		{description: "json", outputFormat: print.JSONOutputFormat, removed: true, want: `"removed": true`},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()
			model := &inputModel{GlobalFlagModel: &globalflags.GlobalFlagModel{OutputFormat: tt.outputFormat}, OrganizationId: testOrganizationId}

			if err := outputResult(params.Printer, model, tt.removed); err != nil {
				t.Fatal(err)
			}

			if got := params.Err.String() + params.Out.String(); !strings.Contains(got, tt.want) {
				t.Errorf("output %q does not contain %q", got, tt.want)
			}
		})
	}
}
