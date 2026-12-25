package accept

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

const testCode = "ABCD-EFGH-JKLM-NPQR"

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		organizationIdFlag: testOrganizationId,
		codeFlag:           testCode,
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
		Code:            testCode,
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
			description: "code is trimmed",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[codeFlag] = "  " + testCode + " "
			}),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "no values",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "code missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, codeFlag)
			}),
			isValid: false,
		},
		{
			description: "code blank",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[codeFlag] = "   "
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
		partner     *sdk.OrganizationPartner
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
			partner:     &sdk.OrganizationPartner{},
			wantErr:     true,
		},
		{
			description: "base",
			model:       fixtureInputModel(),
			partner:     &sdk.OrganizationPartner{PartnerName: "Example IT"},
		},
		{
			description: "json",
			model: fixtureInputModel(func(model *inputModel) {
				model.OutputFormat = print.JSONOutputFormat
			}),
			partner: &sdk.OrganizationPartner{PartnerName: "Example IT"},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.model, tt.partner)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
