package whoami

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	cliErr "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/client"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/tables"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "whoami",
		Short: "Shows the authenticated service account",
		Long:  "Shows the authenticated service account, its owner, the owner's role in each organization and the address the API sees the request from (the address an API allowlist has to hold).",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Show the authenticated service account`,
				"$ lionbackup-cli auth whoami"),
			examples.NewExample(
				`Show the authenticated service account in JSON format`,
				"$ lionbackup-cli auth whoami --output-format json"),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			resp, err := apiClient.Whoami(context.Background())
			if err != nil {
				return cliErr.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, resp)
		},
	}

	return cmd
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	model := inputModel{
		GlobalFlagModel: globalflags.Parse(p, cmd),
	}

	p.DebugInputModel(model)

	return &model, nil
}

func outputResult(p *print.Printer, outputFormat string, who *sdk.Whoami) error {
	if who == nil {
		return fmt.Errorf("response not set")
	}

	return p.OutputResult(outputFormat, who, func() error {
		table := tables.NewTable()
		table.AddRow("SERVICE ACCOUNT", who.ServiceAccount)
		table.AddSeparator()
		table.AddRow("OWNER", who.OwnerEmail)
		table.AddSeparator()
		table.AddRow("OWNER ID", who.OwnerID)
		table.AddSeparator()
		table.AddRow("CLIENT IP", who.ClientIP)

		for _, orgID := range utils.SortedKeys(who.Organizations) {
			table.AddSeparator()
			table.AddRow("ORGANIZATION "+orgID, who.Organizations[orgID])
		}

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
