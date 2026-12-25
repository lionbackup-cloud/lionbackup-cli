package remove

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/client"
	lbUtils "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
)

const (
	userIdArg = "USER_ID"

	organizationIdFlag = "organization-id"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	UserId         int64
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("remove %s", userIdArg),
		Short: "Removes a member from an organization",
		Long: fmt.Sprintf("%s\n%s\n%s",
			"Removes a member from an organization: from every organization role and permission group of the organization, and their direct project grants are dropped.",
			"Organization owners and admins may remove members; an admin cannot remove an owner. The last owner of the organization, or the sole owner of one of its projects, cannot be removed.",
			`The user ID is the ID that "lionbackup-cli organization member list" shows.`,
		),
		Args: args.SingleArg(userIdArg, lbUtils.ValidateUserID),
		Example: examples.Build(
			examples.NewExample(
				`Remove the user with ID 42 from the organization with ID xxx`,
				"$ lionbackup-cli organization member remove 42 --organization-id xxx"),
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

			prompt := fmt.Sprintf("Are you sure you want to remove the user with ID %d from the organization with ID %q? They lose every role and permission group in it.", model.UserId, model.OrganizationId)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			err = apiClient.RemoveMember(ctx, model.OrganizationId, model.UserId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			params.Printer.Info("Removed the user with ID %d from the organization with ID %q\n", model.UserId, model.OrganizationId)

			return nil
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	userId, err := lbUtils.ParseUserID(inputArgs[0])
	if err != nil {
		return nil, &errors.ArgValidationError{
			Arg:     userIdArg,
			Details: err.Error(),
		}
	}

	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		UserId:          userId,
	}

	p.DebugInputModel(model)

	return &model, nil
}
