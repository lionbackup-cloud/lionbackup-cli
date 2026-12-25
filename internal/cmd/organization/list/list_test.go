package list

import (
	"testing"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		limitFlag: "10",
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
		Limit:           utils.Ptr(int64(10)),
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
			isValid:     true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Limit = nil
			}),
		},
		{
			description: "argument given",
			argValues:   []string{"foo"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "limit invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[limitFlag] = "invalid"
			}),
			isValid: false,
		},
		{
			description: "limit invalid 2",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[limitFlag] = "0"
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
		description   string
		outputFormat  string
		organizations []sdk.Organization
		wantErr       bool
	}{
		{
			description: "empty",
		},
		{
			description:   "empty organization",
			organizations: []sdk.Organization{{}},
		},
		{
			description: "organizations",
			organizations: []sdk.Organization{
				{ID: "a", Name: "Example Ltd", Status: "approved", Role: "owner", PaymentMethod: "transfer", APIAllowlist: &sdk.AllowlistSummary{Enforced: true, Count: 2}},
				{ID: "b", Name: "Other Ltd", Status: "approved", Role: "member"},
			},
		},
		{
			description:   "json",
			outputFormat:  print.JSONOutputFormat,
			organizations: []sdk.Organization{{ID: "a"}},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.outputFormat, tt.organizations)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAllowlistSummary(t *testing.T) {
	tests := []struct {
		description string
		summary     *sdk.AllowlistSummary
		expected    string
	}{
		{description: "absent", expected: ""},
		{description: "enforced", summary: &sdk.AllowlistSummary{Enforced: true, Count: 3}, expected: "3 networks, enforced"},
		{description: "not enforced", summary: &sdk.AllowlistSummary{Count: 0}, expected: "0 networks, not enforced"},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			if got := allowlistSummary(tt.summary); got != tt.expected {
				t.Errorf("allowlistSummary() = %q, want %q", got, tt.expected)
			}
		})
	}
}
