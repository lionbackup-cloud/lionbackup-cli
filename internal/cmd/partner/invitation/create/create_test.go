package create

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
		recipientEmailFlag: "owner@example.com",
		billingModeFlag:    "partner",
		noteFlag:           "Praxis Muster",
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
		RecipientEmail:  "owner@example.com",
		BillingMode:     "partner",
		Note:            utils.Ptr("Praxis Muster"),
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
			description: "direct, without note",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[billingModeFlag] = "Direct"
				delete(flagValues, noteFlag)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.BillingMode = "direct"
				model.Note = nil
			}),
		},
		{
			description: "no values",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "recipient missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, recipientEmailFlag)
			}),
			isValid: false,
		},
		{
			description: "recipient invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[recipientEmailFlag] = "no-address"
			}),
			isValid: false,
		},
		{
			description: "recipient too long",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[recipientEmailFlag] = strings.Repeat("a", 250) + "@example.com"
			}),
			isValid: false,
		},
		{
			description: "billing mode missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, billingModeFlag)
			}),
			isValid: false,
		},
		{
			description: "billing mode invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[billingModeFlag] = "customer"
			}),
			isValid: false,
		},
		{
			description: "note too long",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[noteFlag] = strings.Repeat("n", 201)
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
				"recipient_email": "owner@example.com",
				"billing_mode":    "partner",
				"note":            "Praxis Muster",
			},
		},
		{
			description: "empty note is left out",
			model: fixtureInputModel(func(model *inputModel) {
				model.Note = utils.Ptr("")
			}),
			expectedPayload: map[string]any{
				"recipient_email": "owner@example.com",
				"billing_mode":    "partner",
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
	tests := []struct {
		description  string
		outputFormat string
		resp         *sdk.PartnerInvitation
		wantErr      bool
	}{
		{
			description: "nil response",
			wantErr:     true,
		},
		{
			description: "empty invitation",
			resp:        &sdk.PartnerInvitation{},
		},
		{
			description: "base",
			resp: &sdk.PartnerInvitation{
				ID: uuid.NewString(), RecipientEmail: utils.Ptr("owner@example.com"), ExpiresAt: utils.Ptr("2027-01-05 10:00:00"),
				Code: "ABCD-EFGH-IJKL-MNOP", Link: "https://portal.example.com/partner/accept",
			},
		},
		{
			description:  "json",
			outputFormat: print.JSONOutputFormat,
			resp:         &sdk.PartnerInvitation{Code: "ABCD-EFGH-IJKL-MNOP"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()

			err := outputResult(params.Printer, tt.outputFormat, tt.resp)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.resp != nil && tt.resp.Code != "" && !strings.Contains(params.Out.String(), tt.resp.Code) {
				t.Errorf("the code must be in the output, got %q", params.Out.String())
			}
		})
	}
}
