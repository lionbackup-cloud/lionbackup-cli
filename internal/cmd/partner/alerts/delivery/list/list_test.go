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

var testOrganizationId = uuid.NewString()

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		organizationIdFlag: testOrganizationId,
		limitFlag:          "50",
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
		Limit:           utils.Ptr(int64(50)),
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
			description: "without limit",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, limitFlag)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Limit = nil
			}),
		},
		{
			description: "limit 100",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[limitFlag] = "100"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Limit = utils.Ptr(int64(100))
			}),
		},
		{
			description: "limit 0",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[limitFlag] = "0"
			}),
			isValid: false,
		},
		{
			description: "limit 101",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[limitFlag] = "101"
			}),
			isValid: false,
		},
		{
			description: "no values",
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
		deliveries   []sdk.PartnerAlertDelivery
		wantErr      bool
	}{
		{
			description: "empty",
		},
		{
			description: "empty delivery",
			deliveries:  []sdk.PartnerAlertDelivery{{}},
		},
		{
			description: "deliveries",
			deliveries: []sdk.PartnerAlertDelivery{
				{ID: "a", Event: "alert.opened", Channel: "webhook", Status: "failed", Attempts: 5, LastError: utils.Ptr("HTTP 500"), CustomerName: utils.Ptr("Praxis Muster"), ProjectName: utils.Ptr("Server"), Kind: utils.Ptr("size_drop")},
				{ID: "b", Event: "alert.test", Channel: "email", Status: "sent", Attempts: 1, SentAt: utils.Ptr("2026-12-22 10:05:00")},
			},
		},
		{
			description:  "json",
			outputFormat: print.JSONOutputFormat,
			deliveries:   []sdk.PartnerAlertDelivery{{ID: "a"}},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.outputFormat, tt.deliveries)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
