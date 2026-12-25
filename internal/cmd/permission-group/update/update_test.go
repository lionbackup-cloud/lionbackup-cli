package update

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

var (
	testOrganizationId = uuid.NewString()
	testGroupId        = uuid.NewString()
)

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		organizationIdFlag: testOrganizationId,
		nameFlag:           "Office readers",
		levelFlag:          "reader",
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
		GroupId:         testGroupId,
		Name:            utils.Ptr("Office readers"),
		Level:           utils.Ptr("reader"),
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
			argValues:     []string{testGroupId},
			flagValues:    fixtureFlagValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "only level",
			argValues:   []string{testGroupId},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, nameFlag)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Name = nil
			}),
		},
		{
			description: "only name",
			argValues:   []string{testGroupId},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, levelFlag)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Level = nil
			}),
		},
		{
			description: "nothing to update",
			argValues:   []string{testGroupId},
			flagValues: map[string]string{
				organizationIdFlag: testOrganizationId,
			},
			isValid: false,
		},
		{
			description: "no arguments",
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "group id invalid",
			argValues:   []string{"invalid-uuid"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "organization id missing",
			argValues:   []string{testGroupId},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, organizationIdFlag)
			}),
			isValid: false,
		},
		{
			description: "level invalid",
			argValues:   []string{testGroupId},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[levelFlag] = "partner"
			}),
			isValid: false,
		},
		{
			description: "name empty",
			argValues:   []string{testGroupId},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[nameFlag] = ""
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
			description: "base",
			model:       fixtureInputModel(),
			expectedPayload: map[string]any{
				"name":  "Office readers",
				"level": "reader",
			},
		},
		{
			description: "only level",
			model: fixtureInputModel(func(model *inputModel) {
				model.Name = nil
			}),
			expectedPayload: map[string]any{
				"level": "reader",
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
		description  string
		outputFormat string
		resp         *sdk.PermissionGroup
		wantErr      bool
	}{
		{description: "nil response", wantErr: true},
		{description: "empty response", resp: &sdk.PermissionGroup{}},
		{description: "base", resp: &sdk.PermissionGroup{ID: testGroupId, Name: "Office readers", Level: "reader"}},
		{description: "json", outputFormat: print.JSONOutputFormat, resp: &sdk.PermissionGroup{ID: testGroupId}},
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
