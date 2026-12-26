package close

import (
	"strings"
	"testing"
	"uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

var testProjectId = uuid.New().String()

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
				GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault, ProjectId: testProjectId},
			},
		},
		{
			description: "no values",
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

func TestOutputResult(t *testing.T) {
	project := &sdk.Project{ID: testProjectId, Name: "Office", Status: "closing"}

	for format, want := range map[string]string{
		print.PrettyOutputFormat: `Closed project "Office"`,
		print.JSONOutputFormat:   `"status": "closing"`,
		print.YAMLOutputFormat:   "status: closing",
	} {
		t.Run(format, func(t *testing.T) {
			params := testparams.NewTestParams()

			if err := outputResult(params.Printer, format, "Office", project); err != nil {
				t.Fatal(err)
			}

			if got := params.Err.String() + params.Out.String(); !strings.Contains(got, want) {
				t.Errorf("output %q does not contain %q", got, want)
			}
		})
	}
}
