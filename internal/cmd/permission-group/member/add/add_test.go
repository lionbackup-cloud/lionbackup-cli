package add

import (
	"testing"

	"github.com/google/uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
)

var (
	testOrganizationId = uuid.NewString()
	testGroupId        = uuid.NewString()
)

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		organizationIdFlag: testOrganizationId,
		groupIdFlag:        testGroupId,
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
		UserId:          42,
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
			argValues:     []string{"42"},
			flagValues:    fixtureFlagValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "no arguments",
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "user id not numeric",
			argValues:   []string{"it@example.com"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "user id zero",
			argValues:   []string{"0"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "group id missing",
			argValues:   []string{"42"},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, groupIdFlag)
			}),
			isValid: false,
		},
		{
			description: "group id invalid",
			argValues:   []string{"42"},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[groupIdFlag] = "invalid-uuid"
			}),
			isValid: false,
		},
		{
			description: "organization id missing",
			argValues:   []string{"42"},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, organizationIdFlag)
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

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description string
		model       *inputModel
		added       bool
		wantErr     bool
	}{
		{description: "nil model", wantErr: true},
		{description: "nil global flags", model: &inputModel{}, wantErr: true},
		{description: "added", model: fixtureInputModel(), added: true},
		{description: "already in the group", model: fixtureInputModel()},
		{
			description: "json",
			model: fixtureInputModel(func(model *inputModel) {
				model.OutputFormat = print.JSONOutputFormat
			}),
			added: true,
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.model, tt.added)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
