package update

import (
	"context"
	"fmt"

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
	displayNameFlag    = "display-name"
	contactPhoneFlag   = "contact-phone"
	contactEmailFlag   = "contact-email"
	contactURLFlag     = "contact-url"

	displayNameMaxLength  = 100
	contactPhoneMaxLength = 40
	contactEmailMaxLength = 254
	contactURLMaxLength   = 300
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	DisplayName    *string
	ContactPhone   *string
	ContactEmail   *string
	ContactURL     *string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Updates the partner profile",
		Long: fmt.Sprintf("%s\n%s",
			"Updates the display name and the contact the partner's customers see, on their organization page and in the lionbackup Wizard.",
			"A flag left out keeps its value. An empty --contact-phone, --contact-email or --contact-url removes the value; the display name cannot be removed.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Set the display name and the support phone number of the partner organization with ID xxx`,
				`$ lionbackup-cli partner profile update --organization-id xxx --display-name "Muster IT" --contact-phone "+49 7071 12345"`),
			examples.NewExample(
				`Remove the contact URL`,
				`$ lionbackup-cli partner profile update --organization-id xxx --contact-url ""`),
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

			prompt := fmt.Sprintf("Are you sure you want to update the profile of the partner organization with ID %q?", model.OrganizationId)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			resp, err := apiClient.UpdatePartnerProfile(ctx, model.OrganizationId, buildPayload(model))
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
	cmd.Flags().String(displayNameFlag, "", "Name the customers see (1 to 100 characters)")
	cmd.Flags().String(contactPhoneFlag, "", `Support phone number: digits, spaces and "()/.-", an optional leading "+" (at most 40 characters). Empty removes it`)
	cmd.Flags().String(contactEmailFlag, "", "Support e-mail address (at most 254 characters). Empty removes it")
	cmd.Flags().String(contactURLFlag, "", `Support web page, "https://" only (at most 300 characters). Empty removes it`)

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		DisplayName:     flags.FlagToStringPointer(p, cmd, displayNameFlag),
		ContactPhone:    flags.FlagToStringPointer(p, cmd, contactPhoneFlag),
		ContactEmail:    flags.FlagToStringPointer(p, cmd, contactEmailFlag),
		ContactURL:      flags.FlagToStringPointer(p, cmd, contactURLFlag),
	}

	if model.DisplayName != nil && *model.DisplayName == "" {
		return nil, &errors.FlagValidationError{
			Flag:    displayNameFlag,
			Details: "the display name cannot be removed",
		}
	}

	err := validateLengths(&model)
	if err != nil {
		return nil, err
	}

	if model.DisplayName == nil && model.ContactPhone == nil && model.ContactEmail == nil && model.ContactURL == nil {
		return nil, &errors.EmptyUpdateError{}
	}

	p.DebugInputModel(model)

	return &model, nil
}

func validateLengths(model *inputModel) error {
	checks := []struct {
		flag  string
		value *string
		max   int
	}{
		{displayNameFlag, model.DisplayName, displayNameMaxLength},
		{contactPhoneFlag, model.ContactPhone, contactPhoneMaxLength},
		{contactEmailFlag, model.ContactEmail, contactEmailMaxLength},
		{contactURLFlag, model.ContactURL, contactURLMaxLength},
	}

	for _, c := range checks {
		if c.value != nil && len([]rune(*c.value)) > c.max {
			return &errors.FlagValidationError{
				Flag:    c.flag,
				Details: fmt.Sprintf("must have at most %d characters", c.max),
			}
		}
	}

	return nil
}

// buildPayload sends only what was set; an empty contact field is cleared.
func buildPayload(model *inputModel) map[string]any {
	payload := map[string]any{}

	if model.DisplayName != nil {
		payload["display_name"] = *model.DisplayName
	}

	if model.ContactPhone != nil {
		payload["contact_phone"] = partnerutils.EmptyAsNull(*model.ContactPhone)
	}

	if model.ContactEmail != nil {
		payload["contact_email"] = partnerutils.EmptyAsNull(*model.ContactEmail)
	}

	if model.ContactURL != nil {
		payload["contact_url"] = partnerutils.EmptyAsNull(*model.ContactURL)
	}

	return payload
}

func outputResult(p *print.Printer, outputFormat string, resp *sdk.PartnerProfile) error {
	if resp == nil {
		return fmt.Errorf("response is empty")
	}

	return p.OutputResult(outputFormat, resp, func() error {
		p.Info("Updated the partner profile %q\n", resp.DisplayName)
		return nil
	})
}
