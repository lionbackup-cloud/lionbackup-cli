package create

import (
	"strings"
	"testing"
	"uuid"

	"github.com/google/go-cmp/cmp"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

var (
	testOrganizationId = uuid.New().String()
	testZoneId         = uuid.New().String()
)

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		organizationIdFlag:           testOrganizationId,
		nameFlag:                     "Office",
		zoneFlag:                     "de01-1",
		alertEmailFlag:               "it@example.com",
		billingReferenceFlag:         "CC-4711",
		immutableStorageFlag:         "true",
		retentionDaysFlag:            "30",
		autoDeleteAfterRetentionFlag: "false",
		anomalyDetectionFlag:         "true",
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel:          &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
		OrganizationId:           testOrganizationId,
		Name:                     "Office",
		Zone:                     "de01-1",
		AlertEmail:               utils.Ptr("it@example.com"),
		BillingReference:         utils.Ptr("CC-4711"),
		ImmutableStorage:         utils.Ptr(true),
		RetentionDays:            utils.Ptr(int64(30)),
		AutoDeleteAfterRetention: utils.Ptr(false),
		AnomalyDetection:         utils.Ptr(true),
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
				organizationIdFlag: testOrganizationId,
				nameFlag:           "Office",
				zoneFlag:           testZoneId,
			},
			isValid: true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
				OrganizationId:  testOrganizationId,
				Name:            "Office",
				Zone:            testZoneId,
			},
		},
		{
			description: "no values",
			flagValues:  map[string]string{},
			isValid:     false,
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
			description: "zone missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, zoneFlag)
			}),
			isValid: false,
		},
		{
			description: "name of 100 characters with two bytes each",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[nameFlag] = strings.Repeat("ü", 100)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Name = strings.Repeat("ü", 100)
			}),
		},
		{
			description: "name too long",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[nameFlag] = string(make([]byte, 101))
			}),
			isValid: false,
		},
		{
			description: "retention days invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[retentionDaysFlag] = "0"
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
				"name":                        "Office",
				"availability_zone_id":        testZoneId,
				"alert_email":                 "it@example.com",
				"billing_reference":           "CC-4711",
				"immutable_storage":           true,
				"retention_days":              int64(30),
				"auto_delete_after_retention": false,
				"anomaly_detection":           true,
			},
		},
		{
			description: "only required values leave the API's defaults",
			model: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{},
				Name:            "Office",
			},
			expectedPayload: map[string]any{
				"name":                 "Office",
				"availability_zone_id": testZoneId,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			payload := buildPayload(tt.model, testZoneId)

			diff := cmp.Diff(payload, tt.expectedPayload)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description string
		model       *inputModel
		resp        *sdk.Project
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
			resp:        &sdk.Project{},
			wantErr:     true,
		},
		{
			description: "base",
			model:       fixtureInputModel(),
			resp:        &sdk.Project{ID: uuid.New().String(), Name: "Office"},
		},
		{
			description: "json",
			model: fixtureInputModel(func(model *inputModel) {
				model.OutputFormat = print.JSONOutputFormat
			}),
			resp: &sdk.Project{ID: uuid.New().String(), Name: "Office"},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.model, tt.resp)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
