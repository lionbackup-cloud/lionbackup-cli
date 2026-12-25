package create

import (
	"testing"
	"time"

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
		typeFlag:                  "write",
		osFlag:                    "windows",
		usageCountLimitFlag:       "10",
		rateLimitPerMinuteFlag:    "2",
		rateLimitPerHourFlag:      "30",
		zoneReadyTimeoutFlag:      "2m",
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel:    &globalflags.GlobalFlagModel{ProjectId: testProjectId, Verbosity: globalflags.VerbosityDefault},
		Type:               "write",
		OperatingSystem:    utils.Ptr("Windows"),
		UsageCountLimit:    utils.Ptr(int64(10)),
		RateLimitPerMinute: utils.Ptr(int64(2)),
		RateLimitPerHour:   utils.Ptr(int64(30)),
		ZoneReadyTimeout:   2 * time.Minute,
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
				typeFlag:                  "read",
			},
			isValid: true,
			expectedModel: &inputModel{
				GlobalFlagModel:  &globalflags.GlobalFlagModel{ProjectId: testProjectId, Verbosity: globalflags.VerbosityDefault},
				Type:             "read",
				ZoneReadyTimeout: defaultZoneReadyTimeout,
			},
		},
		{
			description: "os in the API's spelling",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[osFlag] = "MACOS"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.OperatingSystem = utils.Ptr("macOS")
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
			description: "type missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, typeFlag)
			}),
			isValid: false,
		},
		{
			description: "type invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[typeFlag] = "admin"
			}),
			isValid: false,
		},
		{
			description: "os invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[osFlag] = "freebsd"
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
			description: "rate limit per minute negative",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[rateLimitPerMinuteFlag] = "-1"
			}),
			isValid: false,
		},
		{
			description: "rate limit per hour zero",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[rateLimitPerHourFlag] = "0"
			}),
			isValid: false,
		},
		{
			description: "zone ready timeout zero",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[zoneReadyTimeoutFlag] = "0s"
			}),
			isValid: false,
		},
		{
			description: "zone ready timeout invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[zoneReadyTimeoutFlag] = "soon"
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

func TestCanonicalOS(t *testing.T) {
	tests := []struct {
		value    *string
		expected *string
	}{
		{value: nil, expected: nil},
		{value: utils.Ptr("linux"), expected: utils.Ptr("Linux")},
		{value: utils.Ptr("windows"), expected: utils.Ptr("Windows")},
		{value: utils.Ptr("macos"), expected: utils.Ptr("macOS")},
	}

	for _, tt := range tests {
		t.Run(utils.PtrString(tt.value), func(t *testing.T) {
			diff := cmp.Diff(canonicalOS(tt.value), tt.expected)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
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
				"type":                  "write",
				"operating_system":      "Windows",
				"usage_count_limit":     int64(10),
				"rate_limit_per_minute": int64(2),
				"rate_limit_per_hour":   int64(30),
			},
		},
		{
			description: "only the type leaves the API's defaults",
			model: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{},
				Type:            "read",
			},
			expectedPayload: map[string]any{
				"type": "read",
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
	resp := &sdk.CreatedToken{ID: uuid.NewString(), Type: "write", Secret: "s3cr3t", ZoneReady: utils.Ptr(false)}

	tests := []struct {
		description string
		model       *inputModel
		resp        *sdk.CreatedToken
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
			resp:        resp,
			wantErr:     true,
		},
		{
			description: "base",
			model:       fixtureInputModel(),
			resp:        resp,
		},
		{
			description: "async, zone not ready yet",
			model: fixtureInputModel(func(model *inputModel) {
				model.Async = true
			}),
			resp: resp,
		},
		{
			description: "json",
			model: fixtureInputModel(func(model *inputModel) {
				model.OutputFormat = print.JSONOutputFormat
			}),
			resp: resp,
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.model, "Office", tt.resp)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
