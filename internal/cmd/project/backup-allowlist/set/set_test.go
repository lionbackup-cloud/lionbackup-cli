package set

import (
	"fmt"
	"strings"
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
		enforcedFlag:              "true",
		revisionFlag:              "4",
		zoneReadyTimeoutFlag:      "30s",
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureNetworkValues() map[string][]string {
	return map[string][]string{
		networkFlag: {"198.51.100.0/24=Office", "203.0.113.7=Branch, 2nd floor", "2001:db8:100::/48"},
	}
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{ProjectId: testProjectId, Verbosity: globalflags.VerbosityDefault},
		Networks: []sdk.AllowlistNetwork{
			{Network: "198.51.100.0/24", Description: utils.Ptr("Office")},
			{Network: "203.0.113.7", Description: utils.Ptr("Branch, 2nd floor")},
			{Network: "2001:db8:100::/48"},
		},
		Enforced:         true,
		EnforcedSet:      true,
		Revision:         utils.Ptr(int64(4)),
		ZoneReadyTimeout: 30 * time.Second,
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		description   string
		flagValues    map[string]string
		networkValues map[string][]string
		isValid       bool
		expectedModel *inputModel
	}{
		{
			description:   "base",
			flagValues:    fixtureFlagValues(),
			networkValues: fixtureNetworkValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "empty list, not enforced",
			flagValues: map[string]string{
				globalflags.ProjectIdFlag: testProjectId,
			},
			isValid: true,
			expectedModel: &inputModel{
				GlobalFlagModel:  &globalflags.GlobalFlagModel{ProjectId: testProjectId, Verbosity: globalflags.VerbosityDefault},
				Networks:         []sdk.AllowlistNetwork{},
				ZoneReadyTimeout: defaultZoneReadyTimeout,
			},
		},
		{
			description: "enforced without networks",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, revisionFlag)
			}),
			isValid: false,
		},
		{
			description:   "project id missing",
			flagValues:    fixtureFlagValues(func(flagValues map[string]string) { delete(flagValues, globalflags.ProjectIdFlag) }),
			networkValues: fixtureNetworkValues(),
			isValid:       false,
		},
		{
			description:   "network invalid",
			flagValues:    fixtureFlagValues(),
			networkValues: map[string][]string{networkFlag: {"office"}},
			isValid:       false,
		},
		{
			description:   "revision negative",
			flagValues:    fixtureFlagValues(func(flagValues map[string]string) { flagValues[revisionFlag] = "-1" }),
			networkValues: fixtureNetworkValues(),
			isValid:       false,
		},
		{
			description:   "zone ready timeout zero",
			flagValues:    fixtureFlagValues(func(flagValues map[string]string) { flagValues[zoneReadyTimeoutFlag] = "0s" }),
			networkValues: fixtureNetworkValues(),
			isValid:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInputWithAdditionalFlags(t, NewCmd, parseInput, tt.expectedModel, nil, tt.flagValues, tt.networkValues, tt.isValid)
		})
	}
}

func TestParseNetworks(t *testing.T) {
	tooMany := make([]string, 0, maxNetworks+1)
	for i := 0; i <= maxNetworks; i++ {
		tooMany = append(tooMany, fmt.Sprintf("203.0.113.%d", i))
	}

	tests := []struct {
		description string
		values      []string
		expected    []sdk.AllowlistNetwork
		wantErr     bool
	}{
		{description: "nil", values: nil, expected: []sdk.AllowlistNetwork{}},
		{description: "cidr", values: []string{"198.51.100.0/24"}, expected: []sdk.AllowlistNetwork{{Network: "198.51.100.0/24"}}},
		{description: "single address", values: []string{"203.0.113.7"}, expected: []sdk.AllowlistNetwork{{Network: "203.0.113.7"}}},
		{
			description: "description with equals sign kept whole",
			values:      []string{" 2001:db8::/32 = VPN=a "},
			expected:    []sdk.AllowlistNetwork{{Network: "2001:db8::/32", Description: utils.Ptr("VPN=a")}},
		},
		{description: "empty description", values: []string{"198.51.100.0/24="}, expected: []sdk.AllowlistNetwork{{Network: "198.51.100.0/24"}}},
		{description: "not a network", values: []string{"office"}, wantErr: true},
		{description: "bad prefix", values: []string{"198.51.100.0/33"}, wantErr: true},
		{description: "empty", values: []string{""}, wantErr: true},
		{description: "description too long", values: []string{"198.51.100.0/24=" + strings.Repeat("x", maxDescriptionLength+1)}, wantErr: true},
		{description: "too many networks", values: tooMany, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got, err := parseNetworks(tt.values)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseNetworks() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			diff := cmp.Diff(got, tt.expected)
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
		expectedPayload sdk.AllowlistInput
	}{
		{
			description: "base",
			model:       fixtureInputModel(),
			expectedPayload: sdk.AllowlistInput{
				Enforced: true,
				Networks: fixtureInputModel().Networks,
			},
		},
		{
			description: "no networks is an empty array",
			model:       &inputModel{GlobalFlagModel: &globalflags.GlobalFlagModel{}},
			expectedPayload: sdk.AllowlistInput{
				Networks: []sdk.AllowlistNetwork{},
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
	resp := &sdk.Allowlist{
		Enforced:  true,
		Networks:  fixtureInputModel().Networks,
		Revision:  5,
		ZoneReady: utils.Ptr(false),
	}

	tests := []struct {
		description string
		model       *inputModel
		resp        *sdk.Allowlist
		wantErr     bool
	}{
		{description: "nil response", model: fixtureInputModel(), wantErr: true},
		{description: "nil global flags", model: &inputModel{}, resp: resp, wantErr: true},
		{description: "base", model: fixtureInputModel(), resp: resp},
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

func TestKeepEnforced(t *testing.T) {
	tests := []struct {
		description string
		model       *inputModel
		current     bool
		isValid     bool
		expected    bool
	}{
		{"flag given wins", fixtureInputModel(func(model *inputModel) { model.Enforced = false }), true, true, false},
		{"flag unset keeps enforced", fixtureInputModel(func(model *inputModel) { model.EnforcedSet = false; model.Enforced = false }), true, true, true},
		{"flag unset keeps off", fixtureInputModel(func(model *inputModel) { model.EnforcedSet = false }), false, true, false},
		{"flag unset, enforced, no networks", fixtureInputModel(func(model *inputModel) {
			model.EnforcedSet = false
			model.Enforced = false
			model.Networks = nil
		}), true, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := keepEnforced(tt.model, tt.current)
			if (err == nil) != tt.isValid {
				t.Fatalf("keepEnforced() error = %v, want valid %t", err, tt.isValid)
			}

			if tt.model.Enforced != tt.expected {
				t.Errorf("Enforced = %t, want %t", tt.model.Enforced, tt.expected)
			}
		})
	}
}
