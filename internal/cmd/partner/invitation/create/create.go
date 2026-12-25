package create

import (
	"context"
	"fmt"
	"slices"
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
	recipientEmailFlag = "recipient-email"
	billingModeFlag    = "billing-mode"
	noteFlag           = "note"

	billingModePartner = "partner"
	billingModeDirect  = "direct"

	recipientEmailMaxLength = 254
	noteMaxLength           = 200
)

var billingModes = []string{billingModePartner, billingModeDirect}

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	RecipientEmail string
	BillingMode    string
	Note           *string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Creates an invitation link",
		Long: fmt.Sprintf("%s\n%s\n%s\n%s",
			"Creates a one-time invitation code for one account, valid for 14 days.",
			"The owner of the customer organization accepts it in the portal, signed in with the account of --recipient-email; nobody else can accept it.",
			`With --billing-mode partner the partner is invoiced from the month of the acceptance (or the month after, if the customer had already stored data in that month); with "direct" the customer is invoiced by lionbackup.`,
			"The code and the link are shown only once, in this answer. lionbackup sends no e-mail: store them right away and pass them on yourself.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Invite the owner owner@example.com, billing the customer through the partner organization with ID xxx`,
				"$ lionbackup-cli partner invitation create --organization-id xxx --recipient-email owner@example.com --billing-mode partner"),
			examples.NewExample(
				`Invite a customer that lionbackup invoices directly, with a note for yourself`,
				`$ lionbackup-cli partner invitation create --organization-id xxx --recipient-email owner@example.com --billing-mode direct --note "Praxis Muster"`),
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

			prompt := fmt.Sprintf("Are you sure you want to create an invitation for %q with billing mode %q?", model.RecipientEmail, model.BillingMode)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			resp, err := apiClient.CreatePartnerInvitation(ctx, model.OrganizationId, buildPayload(model))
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
	cmd.Flags().Var(flags.EmailFlag(), recipientEmailFlag, "E-mail address of the lionbackup account of the customer organization's owner; only that account can accept the invitation. The account need not exist yet")
	cmd.Flags().String(billingModeFlag, "", fmt.Sprintf("Who receives the customer's invoices: %q (the partner) or %q (the customer, from lionbackup)", billingModePartner, billingModeDirect))
	cmd.Flags().String(noteFlag, "", "Note for the partner only, such as the customer it is meant for (at most 200 characters)")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag, recipientEmailFlag, billingModeFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	recipientEmail := flags.FlagToStringValue(p, cmd, recipientEmailFlag)
	if len(recipientEmail) > recipientEmailMaxLength {
		return nil, &errors.FlagValidationError{
			Flag:    recipientEmailFlag,
			Details: fmt.Sprintf("must have at most %d characters", recipientEmailMaxLength),
		}
	}

	billingMode := strings.ToLower(flags.FlagToStringValue(p, cmd, billingModeFlag))
	if !slices.Contains(billingModes, billingMode) {
		return nil, &errors.FlagValidationError{
			Flag:    billingModeFlag,
			Details: fmt.Sprintf("must be one of: %s", strings.Join(billingModes, ", ")),
		}
	}

	note := flags.FlagToStringPointer(p, cmd, noteFlag)
	if note != nil && len([]rune(*note)) > noteMaxLength {
		return nil, &errors.FlagValidationError{
			Flag:    noteFlag,
			Details: fmt.Sprintf("must have at most %d characters", noteMaxLength),
		}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		RecipientEmail:  recipientEmail,
		BillingMode:     billingMode,
		Note:            note,
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildPayload(model *inputModel) map[string]any {
	payload := map[string]any{
		"recipient_email": model.RecipientEmail,
		"billing_mode":    model.BillingMode,
	}

	if model.Note != nil && *model.Note != "" {
		payload["note"] = *model.Note
	}

	return payload
}

func outputResult(p *print.Printer, outputFormat string, resp *sdk.PartnerInvitation) error {
	if resp == nil {
		return fmt.Errorf("response is empty")
	}

	return p.OutputResult(outputFormat, resp, func() error {
		p.Outputf("Created an invitation for %q (ID %s), valid until %s.\n", recipientOf(resp), resp.ID, expiryOf(resp))
		p.Outputf("Code: %s\n", resp.Code)
		p.Outputf("Link: %s\n", resp.Link)
		p.Warn("The code and the link are shown only now. Store them and pass them on to the recipient yourself: lionbackup sends no e-mail.\n")

		return nil
	})
}

func recipientOf(inv *sdk.PartnerInvitation) string {
	if inv.RecipientEmail == nil {
		return ""
	}

	return *inv.RecipientEmail
}

func expiryOf(inv *sdk.PartnerInvitation) string {
	if inv.ExpiresAt == nil {
		return "in 14 days"
	}

	return *inv.ExpiresAt
}
