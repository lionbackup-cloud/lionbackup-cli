package describe

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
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
	projectIdArg = "PROJECT_ID"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	ArgProjectId string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "describe",
		Short: "Shows details of a project",
		Long:  "Shows details of a project.",
		Args:  args.SingleOptionalArg(projectIdArg, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Get the details of the configured project`,
				"$ lionbackup-cli project describe"),
			examples.NewExample(
				`Get the details of a project by explicitly providing the project ID`,
				"$ lionbackup-cli project describe xxx"),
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
			resp, err := apiClient.GetProject(ctx, model.ArgProjectId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, resp)
		},
	}

	return cmd
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	var projectId string
	if len(inputArgs) > 0 {
		projectId = inputArgs[0]
	}

	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" && projectId == "" {
		return nil, fmt.Errorf("project ID needs to be provided either as an argument or as a flag")
	}

	if projectId == "" {
		projectId = globalFlags.ProjectId
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		ArgProjectId:    projectId,
	}

	p.DebugInputModel(model)

	return &model, nil
}

func outputResult(p *print.Printer, outputFormat string, project *sdk.Project) error {
	if project == nil {
		return fmt.Errorf("response not set")
	}

	return p.OutputResult(outputFormat, project, func() error {
		retention := "platform default"
		if project.RetentionDays != nil {
			retention = fmt.Sprintf("%d days", *project.RetentionDays)
		}

		backupAllowlist := ""
		if project.BackupAllowlist != nil {
			backupAllowlist = fmt.Sprintf("%d networks, enforced: %t", project.BackupAllowlist.Count, project.BackupAllowlist.Enforced)
		}

		table := tables.NewTable()
		table.AddRow("ID", project.ID)
		table.AddSeparator()
		table.AddRow("NAME", project.Name)
		table.AddSeparator()
		table.AddRow("STATUS", project.Status)
		table.AddSeparator()
		table.AddRow("ORGANIZATION ID", project.OrganizationID)
		table.AddSeparator()
		table.AddRow("ZONE ID", project.AvailabilityZoneID)
		table.AddSeparator()
		table.AddRow("ALERT EMAIL", lbUtils.PtrString(project.AlertEmail, ""))
		table.AddSeparator()
		table.AddRow("BILLING REFERENCE", lbUtils.PtrString(project.BillingReference, ""))
		table.AddSeparator()
		table.AddRow("IMMUTABLE STORAGE", project.ImmutableStorage)
		table.AddSeparator()
		table.AddRow("RETENTION", retention)
		table.AddSeparator()
		table.AddRow("ANOMALY DETECTION", project.AnomalyDetection)
		table.AddSeparator()
		table.AddRow("ANOMALY PHASE", lbUtils.PtrString(project.AnomalyPhase, ""))
		table.AddSeparator()
		table.AddRow("BACKUP ALLOWLIST", backupAllowlist)
		table.AddSeparator()
		table.AddRow("CREATED", project.CreatedAt)

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
