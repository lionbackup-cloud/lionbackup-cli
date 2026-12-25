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
		Short: "Lists the installation codes of a project",
		Long: fmt.Sprintf("%s\n%s",
			"Lists the installation codes of a project, newest first and at most 100: open, redeemed, revoked and expired ones alike.",
			"Only the last four characters of each code are shown; the code itself is shown only when it is created. Times are UTC.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`List the installation codes of the configured project`,
				"$ lionbackup-cli install-code list"),
			examples.NewExample(
				`List the installation codes of the project with ID xxx in JSON format`,
				"$ lionbackup-cli install-code list --project-id xxx --output-format json"),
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
			codes, err := apiClient.ListInstallCodes(ctx, model.ProjectId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, lbUtils.Limit(codes, model.Limit))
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
	if globalFlags.ProjectId == "" {
		return nil, &errors.ProjectIdError{}
	}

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

func outputResult(p *print.Printer, outputFormat string, codes []sdk.InstallCodeInfo) error {
	return p.OutputResult(outputFormat, codes, func() error {
		if len(codes) == 0 {
			p.Outputf("No installation codes found\n")
			return nil
		}

		table := tables.NewTable()
		table.SetHeader("ID", "CODE", "OS", "STATE", "CREATED", "EXPIRES", "REDEEMED", "REVOKED")

		for i := range codes {
			c := codes[i]
			table.AddRow(
				c.ID,
				"…"+c.CodeHint,
				c.OperatingSystem,
				c.State,
				c.CreatedAt,
				c.ExpiresAt,
				lbUtils.PtrString(c.RedeemedAt, ""),
				lbUtils.PtrString(c.RevokedAt, ""),
			)
		}

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
