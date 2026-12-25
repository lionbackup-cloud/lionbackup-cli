package set

import (
	"net"
	"strings"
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

var testOrganizationId = uuid.NewString()

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		organizationIdFlag: testOrganizationId,
		enforcedFlag:       "true",
		revisionFlag:       "3",
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureNetworkValues() map[string][]string {
	return map[string][]string{
		networkFlag: {"198.51.100.0/24=Office", "2001:db8:100::/48"},
	}
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
		OrganizationId:  testOrganizationId,
		Networks: []sdk.AllowlistNetwork{
			{Network: "198.51.100.0/24", Description: utils.Ptr("Office")},
			{Network: "2001:db8:100::/48"},
		},
		Enforced:    true,
		EnforcedSet: true,
		Revision:    utils.Ptr(int64(3)),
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
			description: "not enforced, no revision",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, enforcedFlag)
				delete(flagValues, revisionFlag)
			}),
			networkValues: fixtureNetworkValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Enforced = false
				model.EnforcedSet = false
				model.Revision = nil
			}),
		},
		{
			description: "empty list, not enforced",
			flagValues: map[string]string{
				organizationIdFlag: testOrganizationId,
			},
			networkValues: map[string][]string{},
			isValid:       true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Networks = []sdk.AllowlistNetwork{}
				model.Enforced = false
				model.EnforcedSet = false
				model.Revision = nil
			}),
		},
		{
			description: "revision zero",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[revisionFlag] = "0"
			}),
			networkValues: fixtureNetworkValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Revision = utils.Ptr(int64(0))
			}),
		},
		{
			description:   "enforced without networks",
			flagValues:    fixtureFlagValues(),
			networkValues: map[string][]string{},
			isValid:       false,
		},
		{
			description:   "single address without prefix",
			flagValues:    fixtureFlagValues(),
			networkValues: map[string][]string{networkFlag: {"203.0.113.7"}},
			isValid:       false,
		},
		{
			description:   "network invalid",
			flagValues:    fixtureFlagValues(),
			networkValues: map[string][]string{networkFlag: {"office=Office"}},
			isValid:       false,
		},
		{
			description: "revision negative",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[revisionFlag] = "-1"
			}),
			networkValues: fixtureNetworkValues(),
			isValid:       false,
		},
		{
			description: "organization id missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, organizationIdFlag)
			}),
			networkValues: fixtureNetworkValues(),
			isValid:       false,
		},
		{
			description: "organization id invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[organizationIdFlag] = "invalid-uuid"
			}),
			networkValues: fixtureNetworkValues(),
			isValid:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInputWithAdditionalFlags(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.networkValues, tt.isValid)
		})
	}
}

func TestParseNetwork(t *testing.T) {
	tests := []struct {
		description string
		value       string
		expected    sdk.AllowlistNetwork
		wantErr     bool
	}{
		{description: "cidr", value: "198.51.100.0/24", expected: sdk.AllowlistNetwork{Network: "198.51.100.0/24"}},
		{description: "with description", value: " 203.0.113.7/32 = CI runner ", expected: sdk.AllowlistNetwork{Network: "203.0.113.7/32", Description: utils.Ptr("CI runner")}},
		{description: "description with equals sign", value: "198.51.100.0/24=a=b", expected: sdk.AllowlistNetwork{Network: "198.51.100.0/24", Description: utils.Ptr("a=b")}},
		{description: "empty description", value: "2001:db8::/32=", expected: sdk.AllowlistNetwork{Network: "2001:db8::/32"}},
		{description: "address only", value: "198.51.100.4", wantErr: true},
		{description: "empty", value: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got, err := parseNetwork(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseNetwork() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			diff := cmp.Diff(tt.expected, got)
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
				Networks: []sdk.AllowlistNetwork{
					{Network: "198.51.100.0/24", Description: utils.Ptr("Office")},
					{Network: "2001:db8:100::/48"},
				},
			},
		},
		{
			description: "nil networks become an empty array",
			model: fixtureInputModel(func(model *inputModel) {
				model.Networks = nil
				model.Enforced = false
			}),
			expectedPayload: sdk.AllowlistInput{Networks: []sdk.AllowlistNetwork{}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			payload := buildPayload(tt.model)

			diff := cmp.Diff(tt.expectedPayload, payload)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}

			if payload.Networks == nil {
				t.Fatalf("networks must not be nil")
			}
		})
	}
}

func TestBuildPrompt(t *testing.T) {
	tests := []struct {
		description string
		model       *inputModel
		clientIP    string
		contains    string
		notContains string
	}{
		{
			description: "not enforced needs no warning",
			model:       fixtureInputModel(func(model *inputModel) { model.Enforced = false }),
			clientIP:    "192.0.2.1",
			contains:    "not enforced?",
			notContains: "WARNING",
		},
		{
			description: "own address unknown",
			model:       fixtureInputModel(),
			contains:    "lionbackup-cli auth whoami",
		},
		{
			description: "own address listed",
			model:       fixtureInputModel(),
			clientIP:    "198.51.100.17",
			contains:    "Your address 198.51.100.17 is in the list.",
			notContains: "WARNING",
		},
		{
			description: "own IPv6 address listed",
			model:       fixtureInputModel(),
			clientIP:    "2001:db8:100::5",
			notContains: "WARNING",
		},
		{
			description: "own address not listed",
			model:       fixtureInputModel(),
			clientIP:    "192.0.2.1",
			contains:    "WARNING: your address 192.0.2.1 is NOT in the list",
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			prompt := buildPrompt(tt.model, tt.clientIP)

			if tt.contains != "" && !strings.Contains(prompt, tt.contains) {
				t.Errorf("prompt %q does not contain %q", prompt, tt.contains)
			}

			if tt.notContains != "" && strings.Contains(prompt, tt.notContains) {
				t.Errorf("prompt %q contains %q", prompt, tt.notContains)
			}
		})
	}
}

func TestContainsIP(t *testing.T) {
	networks := fixtureInputModel().Networks

	if !containsIP(networks, net.ParseIP("198.51.100.255")) {
		t.Errorf("198.51.100.255 should be in 198.51.100.0/24")
	}

	if containsIP(networks, net.ParseIP("198.51.101.1")) {
		t.Errorf("198.51.101.1 should not be in the list")
	}

	if containsIP(nil, net.ParseIP("198.51.100.1")) {
		t.Errorf("an empty list contains nothing")
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description  string
		outputFormat string
		allowlist    *sdk.Allowlist
		wantErr      bool
	}{
		{
			description: "nil response",
			wantErr:     true,
		},
		{
			description: "empty list",
			allowlist:   &sdk.Allowlist{},
		},
		{
			description: "list",
			allowlist: &sdk.Allowlist{
				Enforced:  true,
				Revision:  4,
				Networks:  []sdk.AllowlistNetwork{{Network: "198.51.100.0/24", Description: utils.Ptr("Office")}},
				UpdatedAt: utils.Ptr("2026-12-22T10:00:00Z"),
			},
		},
		{
			description:  "json",
			outputFormat: print.JSONOutputFormat,
			allowlist:    &sdk.Allowlist{Revision: 4},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.outputFormat, tt.allowlist)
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
