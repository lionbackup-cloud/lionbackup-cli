package revoke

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
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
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

// result is the JSON output: whether this call revoked the invitation.
type result struct {
	Id      string `json:"id"`
	Revoked bool   `json:"revoked"`
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("revoke %s", invitationIdArg),
		Short: "Revokes an invitation link",
		Long:  "Revokes an open invitation link, so that its code can no longer be accepted. An invitation that was redeemed, revoked or has expired stays as it is.",
		Args:  args.SingleArg(invitationIdArg, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Revoke the invitation with ID yyy of the partner organization with ID xxx`,
				"$ lionbackup-cli partner invitation revoke yyy --organization-id xxx"),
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

			prompt := fmt.Sprintf("Are you sure you want to revoke the invitation with ID %q?", model.InvitationId)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			revoked, err := apiClient.RevokePartnerInvitation(ctx, model.OrganizationId, model.InvitationId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model, revoked)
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

// outputResult reports the outcome; an invitation that was no longer open is
// no error, as the API treats revoking as idempotent.
func outputResult(p *print.Printer, model *inputModel, revoked bool) error {
	if model == nil || model.GlobalFlagModel == nil {
		return fmt.Errorf("input model is empty")
	}

	return p.OutputResult(model.OutputFormat, result{Id: model.InvitationId, Revoked: revoked}, func() error {
		if revoked {
			p.Info("Revoked the invitation with ID %q\n", model.InvitationId)
		} else {
			p.Info("The invitation with ID %q was no longer open (redeemed, revoked or expired); nothing changed\n", model.InvitationId)
		}

		return nil
	})
}
