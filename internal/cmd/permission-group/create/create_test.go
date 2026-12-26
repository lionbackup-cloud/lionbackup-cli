package create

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

var (
	testOrganizationId = uuid.New().String()
	testProjectId      = uuid.New().String()
)

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		organizationIdFlag: testOrganizationId,
		nameFlag:           "Office writers",
		levelFlag:          "writer",
		boundProjectIdFlag: testProjectId,
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
		OrganizationId:  testOrganizationId,
		Name:            "Office writers",
		Level:           "writer",
		BoundProjectId:  utils.Ptr(testProjectId),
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
			description: "org-wide group",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, boundProjectIdFlag)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.BoundProjectId = nil
			}),
		},
		{
			description: "no values",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "organization id missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, organizationIdFlag)
			}),
			isValid: false,
		},
		{
			description: "level missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, levelFlag)
			}),
			isValid: false,
		},
		{
			description: "level invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[levelFlag] = "member"
			}),
			isValid: false,
		},
		{
			description: "bound project id invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[boundProjectIdFlag] = "invalid-uuid"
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
				model.Name = strings.Repeat("ü", 100)
			}),
		},
		{
			description: "name too long",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[nameFlag] = string(make([]byte, 101))
			}),
			isValid: false,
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
			description: "project-bound group",
			model:       fixtureInputModel(),
			expectedPayload: map[string]any{
				"name":       "Office writers",
				"level":      "writer",
				"project_id": testProjectId,
			},
		},
		{
			description: "org-wide group sends no project",
			model: fixtureInputModel(func(model *inputModel) {
				model.BoundProjectId = nil
			}),
			expectedPayload: map[string]any{
				"name":  "Office writers",
				"level": "writer",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			diff := cmp.Diff(buildPayload(tt.model), tt.expectedPayload)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description string
		model       *inputModel
		resp        *sdk.PermissionGroup
		wantErr     bool
	}{
		{
			description: "nil response",
			model:       fixtureInputModel(),
			wantErr:     true,
		},
		{
			description: "nil global flags",
			model:       &inputModel{},
			resp:        &sdk.PermissionGroup{},
			wantErr:     true,
		},
		{
			description: "base",
			model:       fixtureInputModel(),
			resp:        &sdk.PermissionGroup{ID: uuid.New().String(), Name: "Office writers", Level: "writer"},
		},
		{
			description: "json",
			model: fixtureInputModel(func(model *inputModel) {
				model.OutputFormat = print.JSONOutputFormat
			}),
			resp: &sdk.PermissionGroup{ID: uuid.New().String(), Name: "Office writers", Level: "writer"},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.model, tt.resp)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
