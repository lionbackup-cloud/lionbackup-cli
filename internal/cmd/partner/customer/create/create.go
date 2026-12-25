package create

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/partnerutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/client"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	organizationIdFlag = partnerutils.OrganizationIdFlag
	companyNameFlag    = "company-name"
	companyStreetFlag  = "company-street"
	companyZipCodeFlag = "company-zip-code"
	companyCityFlag    = "company-city"
	countryCodeFlag    = "country-code"
	legalFormFlag      = "legal-form"
	vatIdFlag          = "vat-id"
	ceoNameFlag        = "ceo-name"
	leitwegIdFlag      = "leitweg-id"
	billingEmailFlag   = "billing-email"
	billingModeFlag    = "billing-mode"
	acceptTermsFlag    = "accept-terms"

	billingModePartner = "partner"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	CompanyName    string
	CompanyStreet  string
	CompanyZipCode string
	CompanyCity    string
	CountryCode    *string
	LegalForm      *string
	VatId          *string
	CeoName        string
	LeitwegId      *string
	BillingEmail   string
	BillingMode    *string
	TermsAccepted  bool
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Creates a customer organization",
		Long: fmt.Sprintf("%s\n%s\n%s\n%s",
			"Creates an organization for a customer and links it to the partner at once. The owner of the service account becomes the new organization's owner.",
			"The partner holds the organization until its customer takes it over: it is billed through the partner, and the partner accepts the terms of 72IT GmbH for it (--accept-terms). No SEPA mandate is set up.",
			"To hand the organization over, make the customer's person an owner of it; that person confirms the terms and the invoice e-mail address in the portal.",
			"One new organization a minute per owner.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Create the customer organization "Praxis Muster GmbH" for the partner organization with ID xxx`,
				`$ lionbackup-cli partner customer create --organization-id xxx --company-name "Praxis Muster GmbH" --company-street "Hauptstr. 1" --company-zip-code 72072 --company-city Tübingen --ceo-name "Erika Muster" --billing-email rechnung@example.com --accept-terms`),
			examples.NewExample(
				`Create an Italian customer organization with a VAT ID`,
				`$ lionbackup-cli partner customer create --organization-id xxx --company-name "Studio Rossi Srl" --company-street "Via Roma 1" --company-zip-code 20121 --company-city Milano --country-code IT --legal-form Srl --vat-id IT12345678901 --ceo-name "Mario Rossi" --billing-email fatture@example.com --accept-terms`),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			// Configure API client
			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			prompt := fmt.Sprintf("Are you sure you want to create the customer organization %q, held and billed through the partner organization with ID %q?", model.CompanyName, model.OrganizationId)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			resp, err := apiClient.CreatePartnerCustomer(ctx, model.OrganizationId, buildPayload(model))
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, partnerutils.OrganizationIdUsage)
	cmd.Flags().String(companyNameFlag, "", "Company name, also the organization's name (at most 100 characters)")
	cmd.Flags().String(companyStreetFlag, "", "Street and number (at most 200 characters)")
	cmd.Flags().String(companyZipCodeFlag, "", "Postal code (at most 20 characters)")
	cmd.Flags().String(companyCityFlag, "", "City (at most 100 characters)")
	cmd.Flags().String(countryCodeFlag, "", `Country, ISO 3166-1 alpha-2, one of the countries served. If unset, "DE"`)
	cmd.Flags().String(legalFormFlag, "", `Legal form, one of the country's legal forms (at most 50 characters). If unset, "GmbH"`)
	cmd.Flags().String(vatIdFlag, "", "VAT ID (at most 30 characters)")
	cmd.Flags().String(ceoNameFlag, "", "Name of the managing director (at most 100 characters)")
	cmd.Flags().String(leitwegIdFlag, "", "Leitweg-ID, for public authorities that receive XRechnung invoices")
	cmd.Flags().Var(flags.EmailFlag(), billingEmailFlag, "E-mail address for invoices (at most 200 characters)")
	cmd.Flags().String(billingModeFlag, "", fmt.Sprintf("Billing mode; only %q: the partner is billed until its customer takes the organization over", billingModePartner))
	cmd.Flags().Bool(acceptTermsFlag, false, "Accept the terms of 72IT GmbH for the organization the partner holds; required")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag, companyNameFlag, companyStreetFlag, companyZipCodeFlag, companyCityFlag, ceoNameFlag, billingEmailFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	if !flags.FlagToBoolValue(p, cmd, acceptTermsFlag) {
		return nil, &errors.FlagValidationError{
			Flag:    acceptTermsFlag,
			Details: "the partner accepts the terms of 72IT GmbH for the organization it holds: confirm it with --accept-terms",
		}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		CompanyName:     flags.FlagToStringValue(p, cmd, companyNameFlag),
		CompanyStreet:   flags.FlagToStringValue(p, cmd, companyStreetFlag),
		CompanyZipCode:  flags.FlagToStringValue(p, cmd, companyZipCodeFlag),
		CompanyCity:     flags.FlagToStringValue(p, cmd, companyCityFlag),
		CountryCode:     flags.FlagToStringPointer(p, cmd, countryCodeFlag),
		LegalForm:       flags.FlagToStringPointer(p, cmd, legalFormFlag),
		VatId:           flags.FlagToStringPointer(p, cmd, vatIdFlag),
		CeoName:         flags.FlagToStringValue(p, cmd, ceoNameFlag),
		LeitwegId:       flags.FlagToStringPointer(p, cmd, leitwegIdFlag),
		BillingEmail:    flags.FlagToStringValue(p, cmd, billingEmailFlag),
		BillingMode:     flags.FlagToStringPointer(p, cmd, billingModeFlag),
		TermsAccepted:   true,
	}

	if model.CountryCode != nil {
		code := strings.ToUpper(*model.CountryCode)
		if len(code) != 2 {
			return nil, &errors.FlagValidationError{
				Flag:    countryCodeFlag,
				Details: `must be a two-letter ISO 3166-1 code, such as "DE"`,
			}
		}

		model.CountryCode = &code
	}

	if model.BillingMode != nil && *model.BillingMode != billingModePartner {
		return nil, &errors.FlagValidationError{
			Flag:    billingModeFlag,
			Details: fmt.Sprintf("an organization the partner creates is billed through the partner: only %q is possible", billingModePartner),
		}
	}

	err := validate(&model)
	if err != nil {
		return nil, err
	}

	p.DebugInputModel(model)

	return &model, nil
}

func validate(model *inputModel) error {
	required := []struct {
		flag  string
		value string
		max   int
	}{
		{companyNameFlag, model.CompanyName, 100},
		{companyStreetFlag, model.CompanyStreet, 200},
		{companyZipCodeFlag, model.CompanyZipCode, 20},
		{companyCityFlag, model.CompanyCity, 100},
		{ceoNameFlag, model.CeoName, 100},
		{billingEmailFlag, model.BillingEmail, 200},
	}

	for _, r := range required {
		if strings.TrimSpace(r.value) == "" || len([]rune(r.value)) > r.max {
			return &errors.FlagValidationError{
				Flag:    r.flag,
				Details: fmt.Sprintf("must have 1 to %d characters", r.max),
			}
		}
	}

	optional := []struct {
		flag  string
		value *string
		max   int
	}{
		{legalFormFlag, model.LegalForm, 50},
		{vatIdFlag, model.VatId, 30},
	}

	for _, o := range optional {
		if o.value != nil && len([]rune(*o.value)) > o.max {
			return &errors.FlagValidationError{
				Flag:    o.flag,
				Details: fmt.Sprintf("must have at most %d characters", o.max),
			}
		}
	}

	return nil
}

// buildPayload sends the optional fields only when set, so that the API's
// defaults (DE, GmbH, partner) apply.
func buildPayload(model *inputModel) map[string]any {
	payload := map[string]any{
		"company_name":     model.CompanyName,
		"company_street":   model.CompanyStreet,
		"company_zip_code": model.CompanyZipCode,
		"company_city":     model.CompanyCity,
		"ceo_name":         model.CeoName,
		"billing_email":    model.BillingEmail,
		"terms_accepted":   model.TermsAccepted,
	}

	optional := map[string]*string{
		"country_code": model.CountryCode,
		"legal_form":   model.LegalForm,
		"vat_id":       model.VatId,
		"leitweg_id":   model.LeitwegId,
		"billing_mode": model.BillingMode,
	}

	for key, value := range optional {
		if value != nil && *value != "" {
			payload[key] = *value
		}
	}

	return payload
}

func outputResult(p *print.Printer, outputFormat string, resp *sdk.PartnerCustomer) error {
	if resp == nil {
		return fmt.Errorf("response is empty")
	}

	return p.OutputResult(outputFormat, resp, func() error {
		p.Outputf("Created the customer organization %q. Organization ID: %s\n", resp.CustomerName, resp.CustomerOrgID)
		p.Info("The partner holds it until its customer takes it over: make the customer's person an owner of the organization, who then confirms the terms and the invoice e-mail address in the portal.\n")

		return nil
	})
}
