package add

import (
	"testing"

	"github.com/google/uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

var testOrganizationId = uuid.NewString()

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		organizationIdFlag: testOrganizationId,
		emailFlag:          "tech@example.com",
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
		Email:           "tech@example.com",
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
			description: "no values",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "email missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, emailFlag)
			}),
			isValid: false,
		},
		{
			description: "email invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[emailFlag] = "tech"
			}),
			isValid: false,
		},
		{
			description: "organization id invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[organizationIdFlag] = "invalid-uuid"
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
		technician  *sdk.PartnerTechnician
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
			technician:  &sdk.PartnerTechnician{},
			wantErr:     true,
		},
		{
			description: "base",
			model:       fixtureInputModel(),
			technician:  &sdk.PartnerTechnician{ID: 7, Email: "tech@example.com", Name: "Tech"},
		},
		{
			description: "json",
			model: fixtureInputModel(func(model *inputModel) {
				model.OutputFormat = print.JSONOutputFormat
			}),
			technician: &sdk.PartnerTechnician{ID: 7},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.model, tt.technician)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
