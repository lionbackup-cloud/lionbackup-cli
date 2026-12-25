package list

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

var testProjectId = uuid.NewString()

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		globalflags.ProjectIdFlag: testProjectId,
		limitFlag:                 "10",
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{ProjectId: testProjectId, Verbosity: globalflags.VerbosityDefault},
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
			description: "no limit",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, limitFlag)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Limit = nil
			}),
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
			description: "limit invalid",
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

func TestUsage(t *testing.T) {
	tests := []struct {
		description string
		token       sdk.TokenMeta
		expected    string
	}{
		{description: "no limit", token: sdk.TokenMeta{UsageCount: 3}, expected: "3/unlimited"},
		{description: "limit", token: sdk.TokenMeta{UsageCount: 3, UsageCountLimit: utils.Ptr(int64(10))}, expected: "3/10"},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			if got := usage(&tt.token); got != tt.expected {
				t.Errorf("usage() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestZoneReady(t *testing.T) {
	tests := []struct {
		description string
		token       sdk.TokenMeta
		expected    string
	}{
		{description: "zone does not confirm", token: sdk.TokenMeta{}, expected: "n/a"},
		{description: "confirmed", token: sdk.TokenMeta{ZoneReady: utils.Ptr(true)}, expected: "true"},
		{description: "pending", token: sdk.TokenMeta{ZoneReady: utils.Ptr(false)}, expected: "false"},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			if got := zoneReady(&tt.token); got != tt.expected {
				t.Errorf("zoneReady() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	tokens := []sdk.TokenMeta{
		{ID: uuid.NewString(), Type: "write", OperatingSystem: "Windows", IsActive: true, UsageCount: 2},
		{
			ID:                   uuid.NewString(),
			Type:                 "write",
			OperatingSystem:      "Linux",
			IsActive:             true,
			UsageCountLimit:      utils.Ptr(int64(5)),
			Expire:               utils.Ptr("2027-01-31"),
			PartnerOrgID:         utils.Ptr(uuid.NewString()),
			PartnerAccessEndedAt: utils.Ptr("2026-12-20 10:00:00"),
			ZoneReady:            utils.Ptr(true),
		},
	}

	tests := []struct {
		description  string
		outputFormat string
		tokens       []sdk.TokenMeta
	}{
		{description: "nil"},
		{description: "empty", tokens: []sdk.TokenMeta{}},
		{description: "base", tokens: tokens},
		{description: "json", outputFormat: print.JSONOutputFormat, tokens: tokens},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.outputFormat, tt.tokens)
			if err != nil {
				t.Errorf("outputResult() error = %v", err)
			}
		})
	}
}
