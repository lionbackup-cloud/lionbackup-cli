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
		Short: "Lists all backup tokens of a project",
		Long: fmt.Sprintf("%s\n%s\n%s\n%s",
			"Lists the backup tokens of a project, without their secrets.",
			"PARTNER ORG ID names the partner organization whose technician created a token. Once that partner's access to the organization ended, PARTNER ACCESS ENDED is set:",
			"a read token is then switched off, but a write token keeps working so that no backup fails.",
			"Replace such a write token with one of your own and delete it.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`List all tokens of the configured project`,
				"$ lionbackup-cli token list"),
			examples.NewExample(
				`List all tokens of the project with ID xxx in JSON format`,
				"$ lionbackup-cli token list --project-id xxx --output-format json"),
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
			tokens, err := apiClient.ListTokens(ctx, model.ProjectId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, lbUtils.Limit(tokens, model.Limit))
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

// usage renders the usage count against its limit, such as "3/10" or "3/unlimited".
func usage(t *sdk.TokenMeta) string {
	if t.UsageCountLimit == nil {
		return fmt.Sprintf("%d/unlimited", t.UsageCount)
	}

	return fmt.Sprintf("%d/%d", t.UsageCount, *t.UsageCountLimit)
}

// zoneReady renders zone_ready: null means the zone does not confirm tokens.
func zoneReady(t *sdk.TokenMeta) string {
	if t.ZoneReady == nil {
		return "n/a"
	}

	return fmt.Sprintf("%t", *t.ZoneReady)
}

func outputResult(p *print.Printer, outputFormat string, tokens []sdk.TokenMeta) error {
	return p.OutputResult(outputFormat, tokens, func() error {
		if len(tokens) == 0 {
			p.Outputf("No tokens found\n")
			return nil
		}

		table := tables.NewTable()
		table.SetHeader("ID", "TYPE", "OS", "ACTIVE", "ZONE READY", "USAGE", "EXPIRE", "CREATED", "PARTNER ORG ID", "PARTNER ACCESS ENDED")

		endedWriteTokens := 0

		for i := range tokens {
			t := &tokens[i]

			if t.Type == "write" && t.IsActive && t.PartnerAccessEndedAt != nil {
				endedWriteTokens++
			}

			table.AddRow(
				t.ID,
				t.Type,
				t.OperatingSystem,
				t.IsActive,
				zoneReady(t),
				usage(t),
				lbUtils.PtrString(t.Expire, ""),
				t.CreatedAt,
				lbUtils.PtrString(t.PartnerOrgID, ""),
				lbUtils.PtrString(t.PartnerAccessEndedAt, ""),
			)
		}

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		if endedWriteTokens > 0 {
			p.Warn("%d write token(s) were created by a partner whose access has ended. They keep working: replace them with tokens of your own and delete them.\n", endedWriteTokens)
		}

		return nil
	})
}
