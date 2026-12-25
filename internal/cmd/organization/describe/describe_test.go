package describe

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

func fixtureArgValues(mods ...func(argValues []string)) []string {
	argValues := []string{
		testOrganizationId,
	}
	for _, mod := range mods {
		mod(argValues)
	}

	return argValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
		OrganizationId:  testOrganizationId,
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
			flagValues:    map[string]string{},
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "no arguments",
			argValues:   []string{},
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "two arguments",
			argValues:   []string{testOrganizationId, testOrganizationId},
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "organization id invalid",
			argValues:   []string{"invalid-uuid"},
			flagValues:  map[string]string{},
			isValid:     false,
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
		organization *sdk.OrganizationDetail
		wantErr      bool
	}{
		{
			description: "nil response",
			wantErr:     true,
		},
		{
			description:  "empty organization",
			organization: &sdk.OrganizationDetail{},
		},
		{
			description: "transfer without mandate",
			organization: &sdk.OrganizationDetail{
				Organization: sdk.Organization{
					ID: testOrganizationId, Name: "Example Ltd", Status: "approved", Role: "owner", PaymentMethod: "transfer",
					APIAllowlist: &sdk.AllowlistSummary{Count: 0},
				},
			},
		},
		{
			description: "revoked mandate",
			organization: &sdk.OrganizationDetail{
				Organization: sdk.Organization{ID: testOrganizationId, Name: "Example Ltd", Role: "admin", PaymentMethod: "transfer"},
				SepaMandate: &sdk.SepaMandate{
					Status:        "revoked",
					Reference:     "LBK-1",
					IbanMasked:    "DE89 **** **** **** **** 00",
					AccountHolder: "Example Ltd",
					GrantedAt:     utils.Ptr("2026-10-22 09:14:03"),
					RevokedAt:     utils.Ptr("2026-11-03 16:40:12"),
				},
			},
		},
		{
			description:  "json",
			outputFormat: print.JSONOutputFormat,
			organization: &sdk.OrganizationDetail{Organization: sdk.Organization{ID: testOrganizationId}},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.outputFormat, tt.organization)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
