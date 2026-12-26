package update

import (
	"strings"
	"testing"
	"uuid"

	"github.com/google/go-cmp/cmp"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

var testProjectId = uuid.New().String()

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		globalflags.ProjectIdFlag: testProjectId,
		nameFlag:                  "Office",
		alertEmailFlag:            "it@example.com",
		billingReferenceFlag:      "CC-4711",
		anomalyDetectionFlag:      "true",
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel:  &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault, ProjectId: testProjectId},
		Name:             utils.Ptr("Office"),
		AlertEmail:       utils.Ptr("it@example.com"),
		BillingReference: utils.Ptr("CC-4711"),
		AnomalyDetection: utils.Ptr(true),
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
			description:   "base",
			flagValues:    fixtureFlagValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "only the name",
			flagValues: map[string]string{
				globalflags.ProjectIdFlag: testProjectId,
				nameFlag:                  "Office",
			},
			isValid: true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault, ProjectId: testProjectId},
				Name:            utils.Ptr("Office"),
			},
		},
		{
			description: "empty values clear the fields",
			flagValues: map[string]string{
				globalflags.ProjectIdFlag: testProjectId,
				alertEmailFlag:            "",
				billingReferenceFlag:      "",
			},
			isValid: true,
			expectedModel: &inputModel{
				GlobalFlagModel:  &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault, ProjectId: testProjectId},
				AlertEmail:       utils.Ptr(""),
				BillingReference: utils.Ptr(""),
			},
		},
		{
			description: "no values",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "nothing to update",
			flagValues: map[string]string{
				globalflags.ProjectIdFlag: testProjectId,
			},
			isValid: false,
		},
		{
			description: "project id missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, globalflags.ProjectIdFlag)
			}),
			isValid: false,
		},
		{
			description: "project id invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[globalflags.ProjectIdFlag] = "invalid-uuid"
			}),
			isValid: false,
		},
		{
			description: "name empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[nameFlag] = ""
			}),
			isValid: false,
		},
		{
			description: "name of 100 characters with two bytes each",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[nameFlag] = strings.Repeat("ü", 100)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Name = utils.Ptr(strings.Repeat("ü", 100))
			}),
		},
		{
			description: "name too long",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[nameFlag] = string(make([]byte, 101))
			}),
			isValid: false,
		},
		{
			description: "argument given",
			argValues:   []string{testProjectId},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}

func TestBuildPayload(t *testing.T) {
	tests := []struct {
		description     string
		model           *inputModel
		expectedPayload map[string]any
	}{
		{
			description: "base",
			model:       fixtureInputModel(),
			expectedPayload: map[string]any{
				"name":              "Office",
				"alert_email":       "it@example.com",
				"billing_reference": "CC-4711",
				"anomaly_detection": true,
			},
		},
		{
			description: "empty texts are sent as null",
			model: &inputModel{
				GlobalFlagModel:  &globalflags.GlobalFlagModel{},
				AlertEmail:       utils.Ptr(""),
				BillingReference: utils.Ptr(""),
				AnomalyDetection: utils.Ptr(false),
			},
			expectedPayload: map[string]any{
				"alert_email":       nil,
				"billing_reference": nil,
				"anomaly_detection": false,
			},
		},
		{
			description: "only what was set",
			model: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{},
				Name:            utils.Ptr("Office"),
			},
			expectedPayload: map[string]any{
				"name": "Office",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			payload := buildPayload(tt.model)

			diff := cmp.Diff(payload, tt.expectedPayload)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description  string
		outputFormat string
		resp         *sdk.Project
		wantErr      bool
	}{
		{
			description: "nil response",
			wantErr:     true,
		},
		{
			description: "empty project",
			resp:        &sdk.Project{},
		},
		{
			description: "base",
			resp:        &sdk.Project{ID: testProjectId, Name: "Office"},
		},
		{
			description:  "json",
			outputFormat: print.JSONOutputFormat,
			resp:         &sdk.Project{ID: testProjectId, Name: "Office"},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.outputFormat, tt.resp)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
