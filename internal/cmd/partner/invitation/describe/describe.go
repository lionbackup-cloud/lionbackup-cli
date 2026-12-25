package describe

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
	lbUtils "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/tables"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	invitationIdArg    = "INVITATION_ID"
	organizationIdFlag = partnerutils.OrganizationIdFlag
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	InvitationId   string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("describe %s", invitationIdArg),
		Short: "Shows details of an invitation link",
		Long:  "Shows details of an invitation link of the partner. The code itself is never shown again, only its last four characters.",
		Args:  args.SingleArg(invitationIdArg, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Get the details of the invitation with ID yyy of the partner organization with ID xxx`,
				"$ lionbackup-cli partner invitation describe yyy --organization-id xxx"),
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

			// Call API
			resp, err := apiClient.GetPartnerInvitation(ctx, model.OrganizationId, model.InvitationId)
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

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		InvitationId:    inputArgs[0],
	}

	p.DebugInputModel(model)

	return &model, nil
}

func outputResult(p *print.Printer, outputFormat string, inv *sdk.PartnerInvitation) error {
	if inv == nil {
		return fmt.Errorf("response not set")
	}

	return p.OutputResult(outputFormat, inv, func() error {
		table := tables.NewTable()
		table.AddRow("ID", inv.ID)
		table.AddSeparator()
		table.AddRow("CODE", "..."+inv.CodeHint)
		table.AddSeparator()
		table.AddRow("RECIPIENT", lbUtils.PtrString(inv.RecipientEmail, "none (cannot be accepted)"))
		table.AddSeparator()
		table.AddRow("BILLING MODE", inv.BillingMode)
		table.AddSeparator()
		table.AddRow("STATE", inv.State)
		table.AddSeparator()
		table.AddRow("NOTE", lbUtils.PtrString(inv.Note, ""))
		table.AddSeparator()
		table.AddRow("CREATED", lbUtils.PtrString(inv.CreatedAt, ""))
		table.AddSeparator()
		table.AddRow("EXPIRES", lbUtils.PtrString(inv.ExpiresAt, ""))
		table.AddSeparator()
		table.AddRow("REDEEMED", lbUtils.PtrString(inv.RedeemedAt, ""))
		table.AddSeparator()
		table.AddRow("REVOKED", lbUtils.PtrString(inv.RevokedAt, ""))

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
