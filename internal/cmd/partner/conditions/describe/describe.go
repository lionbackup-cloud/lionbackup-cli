package describe

import (
	"context"
	"fmt"
	"strconv"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/partnerutils"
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
	organizationIdFlag = partnerutils.OrganizationIdFlag
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "describe",
		Short: "Shows the partner conditions",
		Long: fmt.Sprintf("%s\n%s",
			"Shows the rate in force this month and since when, the rates already set for later months, and since when the organization is a partner.",
			"For the partner organization's owners, admins and billing role. Read only: the conditions follow the partner agreement and only lionbackup changes them.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Show the conditions of the partner organization with ID xxx`,
				"$ lionbackup-cli partner conditions describe --organization-id xxx"),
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
			resp, err := apiClient.GetPartnerConditions(ctx, model.OrganizationId)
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
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, partnerutils.OrganizationIdUsage)

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

func formatPercent(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64) + " %"
}

func outputResult(p *print.Printer, outputFormat string, conditions *sdk.PartnerConditions) error {
	if conditions == nil {
		return fmt.Errorf("response not set")
	}

	return p.OutputResult(outputFormat, conditions, func() error {
		rate := "none set"
		if conditions.DiscountPercent != nil {
			rate = formatPercent(*conditions.DiscountPercent)
		}

		table := tables.NewTable()
		table.AddRow("CURRENT RATE", rate)
		table.AddSeparator()
		table.AddRow("VALID FROM", lbUtils.PtrString(conditions.ValidFrom, ""))
		table.AddSeparator()
		table.AddRow("PARTNER SINCE", lbUtils.PtrString(conditions.PartnerSince, ""))

		if len(conditions.Planned) == 0 {
			table.AddSeparator()
			table.AddRow("PLANNED RATES", "none")

			err := table.Display(p)
			if err != nil {
				return fmt.Errorf("render table: %w", err)
			}

			return nil
		}

		planned := tables.NewTable()
		planned.SetTitle("Planned rates")
		planned.SetHeader("VALID FROM", "RATE")

		for _, r := range conditions.Planned {
			planned.AddRow(r.ValidFrom, formatPercent(r.DiscountPercent))
		}

		err := tables.DisplayTables(p, []tables.Table{table, planned})
		if err != nil {
			return fmt.Errorf("render tables: %w", err)
		}

		return nil
	})
}
