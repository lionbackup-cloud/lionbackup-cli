package list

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
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/tables"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	limitFlag = "limit"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	Limit *int64
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lists the organizations",
		Long: fmt.Sprintf("%s\n%s",
			"Lists the organizations the service account's owner has a role in, with that role.",
			"An organization whose enforced API allowlist does not contain the address of this request is left out.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`List all organizations`,
				"$ lionbackup-cli organization list"),
			examples.NewExample(
				`List up to 10 organizations in JSON format`,
				"$ lionbackup-cli organization list --limit 10 --output-format json"),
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
			organizations, err := apiClient.Organizations(ctx)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, lbUtils.Limit(organizations, model.Limit))
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Int64(limitFlag, 0, "Maximum number of entries to list")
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
		Limit:           limit,
	}

	p.DebugInputModel(model)

	return &model, nil
}

func outputResult(p *print.Printer, outputFormat string, organizations []sdk.Organization) error {
	return p.OutputResult(outputFormat, organizations, func() error {
		if len(organizations) == 0 {
			p.Outputf("No organizations found\n")
			return nil
		}

		table := tables.NewTable()
		table.SetHeader("ID", "NAME", "STATUS", "ROLE", "PAYMENT METHOD", "API ALLOWLIST")

		for i := range organizations {
			o := organizations[i]
			table.AddRow(o.ID, o.Name, o.Status, o.Role, o.PaymentMethod, allowlistSummary(o.APIAllowlist))
		}

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}

// allowlistSummary is empty where the API leaves the list out (member and
// partner roles).
func allowlistSummary(a *sdk.AllowlistSummary) string {
	if a == nil {
		return ""
	}

	if a.Enforced {
		return fmt.Sprintf("%d networks, enforced", a.Count)
	}

	return fmt.Sprintf("%d networks, not enforced", a.Count)
}
