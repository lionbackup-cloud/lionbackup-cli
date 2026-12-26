package create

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
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	organizationIdFlag = "organization-id"
	nameFlag           = "name"
	levelFlag          = "level"
	boundProjectIdFlag = "bound-project-id"
)

// levels are the project roles a group can grant (openapi.yaml PermissionGroup).
var levels = []string{"owner", "admin", "writer", "reader", "billing", "auditor", "network"}

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	Name           string
	Level          string
	BoundProjectId *string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Creates a permission group",
		Long: fmt.Sprintf("%s\n%s\n%s",
			"Creates an empty permission group in an organization. Add members with \"permission-group member add\".",
			"Without --bound-project-id the group is org-wide and grants no project role; with it, the group grants its level on that project.",
			"Nobody creates a group above their own role.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Create a group "Office writers" with the level writer on the project with ID yyy in the organization with ID xxx`,
				"$ lionbackup-cli permission-group create --organization-id xxx --name \"Office writers\" --level writer --bound-project-id yyy"),
			examples.NewExample(
				`Create an org-wide group "Auditors" in the organization with ID xxx`,
				"$ lionbackup-cli permission-group create --organization-id xxx --name Auditors --level auditor"),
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

			prompt := fmt.Sprintf("Are you sure you want to create the permission group %q with the level %q?", model.Name, model.Level)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			resp, err := apiClient.CreatePermissionGroup(ctx, model.OrganizationId, buildPayload(model))
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")
	cmd.Flags().String(nameFlag, "", "Group name (at most 100 characters)")
	flags.StringEnumFlag(levelFlag, levels, "Project role the group's members hold on the projects it is bound to").Register(cmd.Flags())
	cmd.Flags().Var(flags.UUIDFlag(), boundProjectIdFlag, "ID of a project of the organization to bind the group to. If unset, the group is org-wide")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag, nameFlag, levelFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	name := flags.FlagToStringValue(p, cmd, nameFlag)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return nil, &errors.FlagValidationError{
			Flag:    nameFlag,
			Details: "must have 1 to 100 characters",
		}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		Name:            name,
		Level:           flags.FlagToStringValue(p, cmd, levelFlag),
		BoundProjectId:  flags.FlagToStringPointer(p, cmd, boundProjectIdFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

func buildPayload(model *inputModel) map[string]any {
	payload := map[string]any{
		"name":  model.Name,
		"level": model.Level,
	}

	if model.BoundProjectId != nil {
		payload["project_id"] = *model.BoundProjectId
	}

	return payload
}

func outputResult(p *print.Printer, model *inputModel, resp *sdk.PermissionGroup) error {
	if resp == nil {
		return fmt.Errorf("response is empty")
	}

	if model.GlobalFlagModel == nil {
		return fmt.Errorf("globalflags are empty")
	}

	return p.OutputResult(model.OutputFormat, resp, func() error {
		p.Outputf("Created permission group %q in the organization with ID %q. Group ID: %s\n", resp.Name, model.OrganizationId, resp.ID)
		return nil
	})
}
