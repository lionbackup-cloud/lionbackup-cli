package update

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

var testOrganizationId = uuid.NewString()

func fixtureArgValues() []string {
	return []string{"42"}
}

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		organizationIdFlag: testOrganizationId,
		roleFlag:           "admin",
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
		UserId:          42,
		Role:            "admin",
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
			argValues:     fixtureArgValues(),
			flagValues:    fixtureFlagValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "role member",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[roleFlag] = "member"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Role = "member"
			}),
		},
		{
			description: "no arguments",
			argValues:   []string{},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "user id not numeric",
			argValues:   []string{"anna@example.com"},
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
			description: "role missing",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, roleFlag)
			}),
			isValid: false,
		},
		{
			description: "role unknown",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[roleFlag] = "partner"
			}),
			isValid: false,
		},
		{
			description: "organization id missing",
			argValues:   fixtureArgValues(),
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
		description  string
		outputFormat string
		member       *sdk.Member
		wantErr      bool
	}{
		{
			description: "nil response",
			wantErr:     true,
		},
		{
			description: "empty member",
			member:      &sdk.Member{},
		},
		{
			description: "base",
			member:      &sdk.Member{ID: 42, Email: utils.Ptr("anna@example.com"), Role: "admin"},
		},
		{
			description:  "json",
			outputFormat: print.JSONOutputFormat,
			member:       &sdk.Member{ID: 42},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.outputFormat, tt.member)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
