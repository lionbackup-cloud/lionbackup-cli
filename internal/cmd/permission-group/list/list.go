package list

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
	organizationIdFlag = "organization-id"
	limitFlag          = "limit"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	Limit          *int64
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lists all permission groups of an organization",
		Long: fmt.Sprintf("%s\n%s",
			"Lists the permission groups you manage in an organization, ordered by name.",
			"An organization owner or admin sees every group; the owner of a project sees the groups bound only to projects they own.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`List all permission groups of the organization with ID xxx`,
				"$ lionbackup-cli permission-group list --organization-id xxx"),
			examples.NewExample(
				`List all permission groups of the organization with ID xxx in JSON format`,
				"$ lionbackup-cli permission-group list --organization-id xxx --output-format json"),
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
			groups, err := apiClient.ListPermissionGroups(ctx, model.OrganizationId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, lbUtils.Limit(groups, model.Limit))
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")
	cmd.Flags().Int64(limitFlag, 0, "Maximum number of entries to list")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	limit := flags.FlagToInt64Pointer(p, cmd, limitFlag)
	if limit != nil && *limit < 1 {
		return nil, &errors.FlagValidationError{
			Flag:    limitFlag,
			Details: "must be greater than 0",
		}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		Limit:           limit,
	}

	p.DebugInputModel(model)

	return &model, nil
}

func outputResult(p *print.Printer, outputFormat string, groups []sdk.PermissionGroup) error {
	return p.OutputResult(outputFormat, groups, func() error {
		if len(groups) == 0 {
			p.Outputf("No permission groups found\n")
			return nil
		}

		table := tables.NewTable()
		table.SetHeader("ID", "NAME", "LEVEL", "PROJECTS", "MEMBERS")

		for i := range groups {
			g := groups[i]

			projects := "none (org-wide)"
			if len(g.ProjectIDs) > 0 {
				projects = strings.Join(g.ProjectIDs, "\n")
			}

			table.AddRow(g.ID, g.Name, g.Level, projects, len(g.Members))
		}

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
