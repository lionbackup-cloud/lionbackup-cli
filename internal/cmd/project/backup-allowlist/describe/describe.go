package describe

import (
	"context"
	"fmt"
	"strings"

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
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "describe",
		Short: "Shows the backup allowlist of a project",
		Long: fmt.Sprintf("%s\n%s",
			"Shows the backup allowlist of a project: its networks, whether it is enforced, and its revision.",
			"ZONE READY tells whether the project's storage zone checks this revision yet; n/a means the zone has never confirmed anything.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Show the backup allowlist of the configured project`,
				"$ lionbackup-cli project backup-allowlist describe"),
			examples.NewExample(
				`Show the backup allowlist of the project with ID xxx in JSON format`,
				"$ lionbackup-cli project backup-allowlist describe --project-id xxx --output-format json"),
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
			resp, err := apiClient.GetBackupAllowlist(ctx, model.ProjectId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, resp)
		},
	}

	return cmd
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &errors.ProjectIdError{}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
	}

	p.DebugInputModel(model)

	return &model, nil
}

// formatNetworks renders one network per line, with its description.
func formatNetworks(networks []sdk.AllowlistNetwork) string {
	lines := make([]string, 0, len(networks))
	for i := range networks {
		line := networks[i].Network
		if networks[i].Description != nil && *networks[i].Description != "" {
			line = fmt.Sprintf("%s (%s)", line, *networks[i].Description)
		}

		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}

func outputResult(p *print.Printer, outputFormat string, allowlist *sdk.Allowlist) error {
	if allowlist == nil {
		return fmt.Errorf("response not set")
	}

	return p.OutputResult(outputFormat, allowlist, func() error {
		zoneReady := "n/a"
		if allowlist.ZoneReady != nil {
			zoneReady = fmt.Sprintf("%t", *allowlist.ZoneReady)
		}

		table := tables.NewTable()
		table.AddRow("ENFORCED", allowlist.Enforced)
		table.AddSeparator()
		table.AddRow("NETWORKS", formatNetworks(allowlist.Networks))
		table.AddSeparator()
		table.AddRow("REVISION", allowlist.Revision)
		table.AddSeparator()
		table.AddRow("ZONE READY", zoneReady)
		table.AddSeparator()
		table.AddRow("UPDATED", lbUtils.PtrString(allowlist.UpdatedAt, "never"))

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
