package delete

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
	groupIdArg = "GROUP_ID"

	organizationIdFlag = "organization-id"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	GroupId        string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("delete %s", groupIdArg),
		Short: "Deletes a permission group",
		Long: fmt.Sprintf("%s\n%s",
			"Deletes an empty permission group. Remove its members first with \"permission-group member remove\".",
			"A project's owner group is permanent and cannot be deleted.",
		),
		Args: args.SingleArg(groupIdArg, lbUtils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Delete the permission group with ID xxx in the organization with ID yyy`,
				"$ lionbackup-cli permission-group delete xxx --organization-id yyy"),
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

			groupLabel := model.GroupId

			group, err := apiClient.GetPermissionGroup(ctx, model.OrganizationId, model.GroupId)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get permission group: %v", err)
			} else if group != nil {
				groupLabel = group.Name
			}

			prompt := fmt.Sprintf("Are you sure you want to delete the permission group %q?", groupLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			err = apiClient.DeletePermissionGroup(ctx, model.OrganizationId, model.GroupId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			params.Printer.Info("Deleted permission group %q\n", groupLabel)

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
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		GroupId:         inputArgs[0],
	}

	p.DebugInputModel(model)

	return &model, nil
}
