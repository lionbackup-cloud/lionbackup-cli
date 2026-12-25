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
	groupIdFlag        = "group-id"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	GroupId        string
	UserId         int64
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("remove %s", userIdArg),
		Short: "Removes a member from a permission group",
		Long: fmt.Sprintf("%s\n%s",
			"Removes a user from a permission group. A user who is not in the group is not found.",
			"An owner group keeps at least one member (add the new owner first), and no project loses its last owner.",
		),
		Args: args.SingleArg(userIdArg, lbUtils.ValidateUserID),
		Example: examples.Build(
			examples.NewExample(
				`Remove the user with ID 42 from the permission group with ID xxx in the organization with ID yyy`,
				"$ lionbackup-cli permission-group member remove 42 --group-id xxx --organization-id yyy"),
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

			prompt := fmt.Sprintf("Are you sure you want to remove the user %d from the permission group %q?", model.UserId, model.GroupId)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			err = apiClient.RemovePermissionGroupMember(ctx, model.OrganizationId, model.GroupId, model.UserId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			params.Printer.Info("Removed the user %d from the permission group %q\n", model.UserId, model.GroupId)

			return nil
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")
	cmd.Flags().Var(flags.UUIDFlag(), groupIdFlag, "Permission group ID")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag, groupIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	userId, err := lbUtils.ParseUserID(inputArgs[0])
	if err != nil {
		return nil, &errors.ArgValidationError{
			Arg:     userIdArg,
			Details: err.Error(),
		}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		GroupId:         flags.FlagToStringValue(p, cmd, groupIdFlag),
		UserId:          userId,
	}

	p.DebugInputModel(model)

	return &model, nil
}
