package update

import (
	"context"
	"fmt"
	"unicode/utf8"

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
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	groupIdArg = "GROUP_ID"

	organizationIdFlag = "organization-id"
	nameFlag           = "name"
	levelFlag          = "level"
)

// levels are the project roles a group can grant (openapi.yaml PermissionGroup).
var levels = []string{"owner", "admin", "writer", "reader", "billing", "auditor", "network"}

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	GroupId        string
	Name           *string
	Level          *string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("update %s", groupIdArg),
		Short: "Updates a permission group",
		Long: fmt.Sprintf("%s\n%s\n%s",
			"Renames a permission group and/or changes its level.",
			"Name and level are two writes, in that order: if the new level is refused, the new name is already applied.",
			"A project's owner group keeps its name and level, and nobody raises a group above their own role.",
		),
		Args: args.SingleArg(groupIdArg, lbUtils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Rename the permission group with ID xxx in the organization with ID yyy`,
				"$ lionbackup-cli permission-group update xxx --organization-id yyy --name \"Office readers\""),
			examples.NewExample(
				`Change the level of the permission group with ID xxx to reader`,
				"$ lionbackup-cli permission-group update xxx --organization-id yyy --level reader"),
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

			prompt := fmt.Sprintf("Are you sure you want to update the permission group %q?", groupLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			resp, err := apiClient.UpdatePermissionGroup(ctx, model.OrganizationId, model.GroupId, buildPayload(model))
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
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")
	cmd.Flags().String(nameFlag, "", "Group name (at most 100 characters)")
	flags.StringEnumFlag(levelFlag, levels, "Project role the group's members hold on the projects it is bound to").Register(cmd.Flags())

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	name := flags.FlagToStringPointer(p, cmd, nameFlag)
	if name != nil && (*name == "" || utf8.RuneCountInString(*name) > 100) {
		return nil, &errors.FlagValidationError{
			Flag:    nameFlag,
			Details: "must have 1 to 100 characters",
		}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		GroupId:         inputArgs[0],
		Name:            name,
		Level:           flags.FlagToStringPointer(p, cmd, levelFlag),
	}

	if model.Name == nil && model.Level == nil {
		return nil, &errors.EmptyUpdateError{}
	}

	p.DebugInputModel(model)

	return &model, nil
}

// buildPayload sends only what was set.
func buildPayload(model *inputModel) map[string]any {
	payload := map[string]any{}

	if model.Name != nil {
		payload["name"] = *model.Name
	}

	if model.Level != nil {
		payload["level"] = *model.Level
	}

	return payload
}

func outputResult(p *print.Printer, outputFormat string, resp *sdk.PermissionGroup) error {
	if resp == nil {
		return fmt.Errorf("response is empty")
	}

	return p.OutputResult(outputFormat, resp, func() error {
		p.Info("Updated permission group %q, level %q\n", resp.Name, resp.Level)
		return nil
	})
}
