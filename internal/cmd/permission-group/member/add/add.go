package add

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

// result is the JSON output: whether this call added the user.
type result struct {
	GroupId string `json:"group_id"`
	UserId  int64  `json:"user_id"`
	Added   bool   `json:"added"`
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("add %s", userIdArg),
		Short: "Adds a member to a permission group",
		Long: fmt.Sprintf("%s\n%s",
			"Adds a member of the organization to a permission group. Only members of the organization join its groups: invite the user first.",
			"A user already in the group stays in it, and nothing changes.",
		),
		Args: args.SingleArg(userIdArg, lbUtils.ValidateUserID),
		Example: examples.Build(
			examples.NewExample(
				`Add the user with ID 42 to the permission group with ID xxx in the organization with ID yyy`,
				"$ lionbackup-cli permission-group member add 42 --group-id xxx --organization-id yyy"),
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

			prompt := fmt.Sprintf("Are you sure you want to add the user %d to the permission group %q?", model.UserId, model.GroupId)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			added, err := apiClient.AddPermissionGroupMember(ctx, model.OrganizationId, model.GroupId, model.UserId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model, added)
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

func outputResult(p *print.Printer, model *inputModel, added bool) error {
	if model == nil || model.GlobalFlagModel == nil {
		return fmt.Errorf("input model is empty")
	}

	out := result{GroupId: model.GroupId, UserId: model.UserId, Added: added}

	return p.OutputResult(model.OutputFormat, out, func() error {
		if added {
			p.Info("Added the user %d to the permission group %q\n", model.UserId, model.GroupId)
		} else {
			p.Info("The user %d already is in the permission group %q, nothing changed\n", model.UserId, model.GroupId)
		}

		return nil
	})
}
