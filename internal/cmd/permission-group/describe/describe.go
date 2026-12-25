package describe

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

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
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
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
		Use:   fmt.Sprintf("describe %s", groupIdArg),
		Short: "Shows details of a permission group",
		Long:  "Shows details of a permission group: its level, the projects it is bound to and its members.",
		Args:  args.SingleArg(groupIdArg, lbUtils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Get the details of the permission group with ID xxx in the organization with ID yyy`,
				"$ lionbackup-cli permission-group describe xxx --organization-id yyy"),
			examples.NewExample(
				`Get the details of the permission group with ID xxx in JSON format`,
				"$ lionbackup-cli permission-group describe xxx --organization-id yyy --output-format json"),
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
			resp, err := apiClient.GetPermissionGroup(ctx, model.OrganizationId, model.GroupId)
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

func outputResult(p *print.Printer, outputFormat string, group *sdk.PermissionGroup) error {
	if group == nil {
		return fmt.Errorf("response not set")
	}

	return p.OutputResult(outputFormat, group, func() error {
		projects := "none (org-wide, grants no project role)"
		if len(group.ProjectIDs) > 0 {
			projects = strings.Join(group.ProjectIDs, "\n")
		}

		members := make([]string, 0, len(group.Members))
		for i := range group.Members {
			m := group.Members[i]

			member := fmt.Sprintf("%d %s", m.ID, m.Email)
			if m.Name != nil && *m.Name != "" {
				member = fmt.Sprintf("%s (%s)", member, *m.Name)
			}

			members = append(members, member)
		}

		table := tables.NewTable()
		table.AddRow("ID", group.ID)
		table.AddSeparator()
		table.AddRow("NAME", group.Name)
		table.AddSeparator()
		table.AddRow("LEVEL", group.Level)
		table.AddSeparator()
		table.AddRow("PROJECTS", projects)
		table.AddSeparator()
		table.AddRow("MEMBERS", strings.Join(members, "\n"))

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
