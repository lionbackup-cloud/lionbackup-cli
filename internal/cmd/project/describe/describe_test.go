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
	testProjectId      = uuid.NewString()
	testOtherProjectId = uuid.NewString()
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
			description: "project id as argument",
			argValues:   []string{testProjectId},
			flagValues:  map[string]string{},
			isValid:     true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
				ArgProjectId:    testProjectId,
			},
		},
		{
			description: "project id as flag",
			argValues:   []string{},
			flagValues:  map[string]string{globalflags.ProjectIdFlag: testProjectId},
			isValid:     true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault, ProjectId: testProjectId},
				ArgProjectId:    testProjectId,
			},
		},
		{
			description: "argument wins over flag",
			argValues:   []string{testOtherProjectId},
			flagValues:  map[string]string{globalflags.ProjectIdFlag: testProjectId},
			isValid:     true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault, ProjectId: testProjectId},
				ArgProjectId:    testOtherProjectId,
			},
		},
		{
			description: "no values",
			argValues:   []string{},
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "project id argument invalid",
			argValues:   []string{"invalid-uuid"},
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "project id flag invalid",
			argValues:   []string{},
			flagValues:  map[string]string{globalflags.ProjectIdFlag: "invalid-uuid"},
			isValid:     false,
		},
		{
			description: "two arguments",
			argValues:   []string{testProjectId, testOtherProjectId},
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

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description  string
		outputFormat string
		project      *sdk.Project
		wantErr      bool
	}{
		{
			description: "nil response",
			wantErr:     true,
		},
		{
			description: "empty project",
			project:     &sdk.Project{},
		},
		{
			description: "full project",
			project: &sdk.Project{
				ID:                 testProjectId,
				Name:               "Office",
				Status:             "active",
				OrganizationID:     uuid.NewString(),
				AvailabilityZoneID: uuid.NewString(),
				AlertEmail:         utils.Ptr("it@example.com"),
				BillingReference:   utils.Ptr("CC-4711"),
				AnomalyDetection:   true,
				AnomalyPhase:       utils.Ptr("learning"),
				ImmutableStorage:   true,
				RetentionDays:      utils.Ptr(int64(30)),
				BackupAllowlist:    &sdk.AllowlistSummary{Enforced: true, Count: 2},
				CreatedAt:          "2026-12-01 10:00:00",
			},
		},
		{
			description:  "json",
			outputFormat: print.JSONOutputFormat,
			project:      &sdk.Project{ID: testProjectId},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.outputFormat, tt.project)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
