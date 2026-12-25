package update

import (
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
		displayNameFlag:    "Muster IT",
		contactPhoneFlag:   "+49 7071 12345",
		contactEmailFlag:   "support@example.com",
		contactURLFlag:     "https://example.com",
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
		DisplayName:     utils.Ptr("Muster IT"),
		ContactPhone:    utils.Ptr("+49 7071 12345"),
		ContactEmail:    utils.Ptr("support@example.com"),
		ContactURL:      utils.Ptr("https://example.com"),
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
			description: "only the display name",
			flagValues: map[string]string{
				organizationIdFlag: testOrganizationId,
				displayNameFlag:    "Muster IT",
			},
			isValid: true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
				OrganizationId:  testOrganizationId,
				DisplayName:     utils.Ptr("Muster IT"),
			},
		},
		{
			description: "empty contact fields are kept to clear them",
			flagValues: map[string]string{
				organizationIdFlag: testOrganizationId,
				contactPhoneFlag:   "",
				contactURLFlag:     "",
			},
			isValid: true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
				OrganizationId:  testOrganizationId,
				ContactPhone:    utils.Ptr(""),
				ContactURL:      utils.Ptr(""),
			},
		},
		{
			description: "nothing to update",
			flagValues: map[string]string{
				organizationIdFlag: testOrganizationId,
			},
			isValid: false,
		},
		{
			description: "organization id missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, organizationIdFlag)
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
		{
			description: "empty display name",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[displayNameFlag] = ""
			}),
			isValid: false,
		},
		{
			description: "display name too long",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[displayNameFlag] = strings.Repeat("a", 101)
			}),
			isValid: false,
		},
		{
			description: "phone too long",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[contactPhoneFlag] = strings.Repeat("1", 41)
			}),
			isValid: false,
		},
		{
			description: "url too long",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[contactURLFlag] = "https://" + strings.Repeat("a", 300)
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
				"display_name":  "Muster IT",
				"contact_phone": "+49 7071 12345",
				"contact_email": "support@example.com",
				"contact_url":   "https://example.com",
			},
		},
		{
			description: "empty values clear the contact fields",
			model: &inputModel{
				ContactPhone: utils.Ptr(""),
				ContactEmail: utils.Ptr(""),
				ContactURL:   utils.Ptr(""),
			},
			expectedPayload: map[string]any{
				"contact_phone": nil,
				"contact_email": nil,
				"contact_url":   nil,
			},
		},
		{
			description:     "unset fields are left out",
			model:           &inputModel{DisplayName: utils.Ptr("X")},
			expectedPayload: map[string]any{"display_name": "X"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			payload := buildPayload(tt.model)

			diff := cmp.Diff(payload, tt.expectedPayload)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description  string
		outputFormat string
		resp         *sdk.PartnerProfile
		wantErr      bool
	}{
		{
			description: "nil response",
			wantErr:     true,
		},
		{
			description: "base",
			resp:        &sdk.PartnerProfile{DisplayName: "Muster IT"},
		},
		{
			description:  "json",
			outputFormat: print.JSONOutputFormat,
			resp:         &sdk.PartnerProfile{DisplayName: "Muster IT"},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.outputFormat, tt.resp)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
