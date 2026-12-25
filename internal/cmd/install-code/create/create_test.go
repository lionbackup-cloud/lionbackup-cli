package create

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

var testProjectId = uuid.NewString()

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		globalflags.ProjectIdFlag: testProjectId,
		osFlag:                    "linux",
		validDaysFlag:             "3",
		usageCountLimitFlag:       "10",
		rateLimitPerMinuteFlag:    "2",
		rateLimitPerHourFlag:      "30",
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel:    &globalflags.GlobalFlagModel{ProjectId: testProjectId, Verbosity: globalflags.VerbosityDefault},
		OperatingSystem:    "Linux",
		ValidDays:          3,
		UsageCountLimit:    utils.Ptr(int64(10)),
		RateLimitPerMinute: utils.Ptr(int64(2)),
		RateLimitPerHour:   utils.Ptr(int64(30)),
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
			description: "required only",
			flagValues: map[string]string{
				globalflags.ProjectIdFlag: testProjectId,
				osFlag:                    "WINDOWS",
			},
			isValid: true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{ProjectId: testProjectId, Verbosity: globalflags.VerbosityDefault},
				OperatingSystem: "Windows",
				ValidDays:       defaultValidDays,
			},
		},
		{
			description: "project id missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, globalflags.ProjectIdFlag)
			}),
			isValid: false,
		},
		{
			description: "os missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, osFlag)
			}),
			isValid: false,
		},
		{
			description: "os macOS not supported",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[osFlag] = "macos"
			}),
			isValid: false,
		},
		{
			description: "valid days zero",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[validDaysFlag] = "0"
			}),
			isValid: false,
		},
		{
			description: "valid days too many",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[validDaysFlag] = "8"
			}),
			isValid: false,
		},
		{
			description: "usage count limit zero",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[usageCountLimitFlag] = "0"
			}),
			isValid: false,
		},
		{
			description: "rate limit per hour negative",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[rateLimitPerHourFlag] = "-5"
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
				"operating_system":      "Linux",
				"valid_days":            int64(3),
				"usage_count_limit":     int64(10),
				"rate_limit_per_minute": int64(2),
				"rate_limit_per_hour":   int64(30),
			},
		},
		{
			description: "no limits",
			model: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{},
				OperatingSystem: "Windows",
				ValidDays:       1,
			},
			expectedPayload: map[string]any{
				"operating_system": "Windows",
				"valid_days":       int64(1),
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
	resp := &sdk.InstallCode{
		ID:              uuid.NewString(),
		Code:            "ABCD-EFGH-IJKL-MNOP",
		OperatingSystem: "Windows",
		ValidDays:       1,
		ExpiresAt:       "2026-12-23 10:00:00",
		DownloadURL:     "https://example.com/wizard.exe",
	}

	tests := []struct {
		description  string
		outputFormat string
		resp         *sdk.InstallCode
		wantErr      bool
	}{
		{description: "nil response", wantErr: true},
		{description: "empty response", resp: &sdk.InstallCode{}},
		{description: "base", resp: resp},
		{description: "json", outputFormat: print.JSONOutputFormat, resp: resp},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.outputFormat, "Office", tt.resp)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
