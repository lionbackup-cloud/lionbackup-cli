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

var (
	testProjectId = uuid.NewString()
	testCodeId    = uuid.NewString()
)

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
			argValues:   []string{testCodeId},
			flagValues:  map[string]string{globalflags.ProjectIdFlag: testProjectId},
			isValid:     true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{ProjectId: testProjectId, Verbosity: globalflags.VerbosityDefault},
				CodeId:          testCodeId,
			},
		},
		{
			description: "no arguments",
			flagValues:  map[string]string{globalflags.ProjectIdFlag: testProjectId},
			isValid:     false,
		},
		{
			description: "code id invalid",
			argValues:   []string{"ABCD-EFGH-IJKL-MNOP"},
			flagValues:  map[string]string{globalflags.ProjectIdFlag: testProjectId},
			isValid:     false,
		},
		{
			description: "project id missing",
			argValues:   []string{testCodeId},
			flagValues:  map[string]string{},
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}

func TestLimit(t *testing.T) {
	if got := limit(nil); got != "unlimited" {
		t.Errorf("limit(nil) = %q, want %q", got, "unlimited")
	}

	if got := limit(utils.Ptr(int64(5))); got != "5" {
		t.Errorf("limit(5) = %q, want %q", got, "5")
	}
}

func TestOutputResult(t *testing.T) {
	code := &sdk.InstallCodeInfo{
		ID:              testCodeId,
		ProjectID:       testProjectId,
		CodeHint:        "MNOP",
		OperatingSystem: "Windows",
		State:           "redeemed",
		RedeemedAt:      utils.Ptr("2026-12-22 11:00:00"),
		UsageCountLimit: utils.Ptr(int64(10)),
	}

	tests := []struct {
		description  string
		outputFormat string
		code         *sdk.InstallCodeInfo
		wantErr      bool
	}{
		{description: "nil response", wantErr: true},
		{description: "empty response", code: &sdk.InstallCodeInfo{}},
		{description: "base", code: code},
		{description: "json", outputFormat: print.JSONOutputFormat, code: code},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.outputFormat, tt.code)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
