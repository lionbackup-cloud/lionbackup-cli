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
		companyNameFlag:    "Praxis Muster GmbH",
		companyStreetFlag:  "Hauptstr. 1",
		companyZipCodeFlag: "72072",
		companyCityFlag:    "Tübingen",
		countryCodeFlag:    "de",
		legalFormFlag:      "GmbH",
		vatIdFlag:          "DE123456789",
		ceoNameFlag:        "Erika Muster",
		leitwegIdFlag:      "991-12345-67",
		billingEmailFlag:   "rechnung@example.com",
		billingModeFlag:    "partner",
		acceptTermsFlag:    "true",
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
		CompanyName:     "Praxis Muster GmbH",
		CompanyStreet:   "Hauptstr. 1",
		CompanyZipCode:  "72072",
		CompanyCity:     "Tübingen",
		CountryCode:     utils.Ptr("DE"),
		LegalForm:       utils.Ptr("GmbH"),
		VatId:           utils.Ptr("DE123456789"),
		CeoName:         "Erika Muster",
		LeitwegId:       utils.Ptr("991-12345-67"),
		BillingEmail:    "rechnung@example.com",
		BillingMode:     utils.Ptr("partner"),
		TermsAccepted:   true,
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
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				for _, f := range []string{countryCodeFlag, legalFormFlag, vatIdFlag, leitwegIdFlag, billingModeFlag} {
					delete(flagValues, f)
				}
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.CountryCode = nil
				model.LegalForm = nil
				model.VatId = nil
				model.LeitwegId = nil
				model.BillingMode = nil
			}),
		},
		{
			description: "no values",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "terms not accepted",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, acceptTermsFlag)
			}),
			isValid: false,
		},
		{
			description: "terms declined",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[acceptTermsFlag] = "false"
			}),
			isValid: false,
		},
		{
			description: "billing mode direct",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[billingModeFlag] = "direct"
			}),
			isValid: false,
		},
		{
			description: "company name missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, companyNameFlag)
			}),
			isValid: false,
		},
		{
			description: "company name blank",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[companyNameFlag] = "  "
			}),
			isValid: false,
		},
		{
			description: "zip code too long",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[companyZipCodeFlag] = strings.Repeat("1", 21)
			}),
			isValid: false,
		},
		{
			description: "billing email invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[billingEmailFlag] = "no-address"
			}),
			isValid: false,
		},
		{
			description: "country code invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[countryCodeFlag] = "DEU"
			}),
			isValid: false,
		},
		{
			description: "vat id too long",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[vatIdFlag] = strings.Repeat("X", 31)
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
	required := map[string]any{
		"company_name":     "Praxis Muster GmbH",
		"company_street":   "Hauptstr. 1",
		"company_zip_code": "72072",
		"company_city":     "Tübingen",
		"ceo_name":         "Erika Muster",
		"billing_email":    "rechnung@example.com",
		"terms_accepted":   true,
	}

	full := map[string]any{
		"country_code": "DE",
		"legal_form":   "GmbH",
		"vat_id":       "DE123456789",
		"leitweg_id":   "991-12345-67",
		"billing_mode": "partner",
	}
	for k, v := range required {
		full[k] = v
	}

	tests := []struct {
		description     string
		model           *inputModel
		expectedPayload map[string]any
	}{
		{
			description:     "base",
			model:           fixtureInputModel(),
			expectedPayload: full,
		},
		{
			description: "optional fields left out",
			model: fixtureInputModel(func(model *inputModel) {
				model.CountryCode = nil
				model.LegalForm = nil
				model.VatId = utils.Ptr("")
				model.LeitwegId = nil
				model.BillingMode = nil
			}),
			expectedPayload: required,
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
		resp         *sdk.PartnerCustomer
		wantErr      bool
	}{
		{
			description: "nil response",
			wantErr:     true,
		},
		{
			description: "base",
			resp:        &sdk.PartnerCustomer{CustomerOrgID: uuid.NewString(), CustomerName: "Praxis Muster GmbH"},
		},
		{
			description:  "json",
			outputFormat: print.JSONOutputFormat,
			resp:         &sdk.PartnerCustomer{CustomerOrgID: uuid.NewString()},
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
