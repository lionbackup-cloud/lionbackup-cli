package list

import (
	"context"
	"fmt"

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
	limitFlag          = "limit"

	maxLimit = 100
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	Limit          *int64
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lists the partner's recent alert deliveries",
		Long: fmt.Sprintf("%s\n%s",
			"Lists the latest deliveries of alerts and test alerts to the partner's targets, newest first: 20 unless --limit says otherwise.",
			"A delivery is pending until the next delivery run (about every five minutes) and between retries, then sent, or failed after the last attempt; cancelled when the target was removed, or the release on the project ended, before it went out.", //nolint:misspell // "cancelled" is the API's status value
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`List the latest alert deliveries of the partner organization with ID xxx`,
				"$ lionbackup-cli partner alerts delivery list --organization-id xxx"),
			examples.NewExample(
				`List the latest 100 alert deliveries in JSON format`,
				"$ lionbackup-cli partner alerts delivery list --organization-id xxx --limit 100 --output-format json"),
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

			limit := 0
			if model.Limit != nil {
				limit = int(*model.Limit)
			}

			// Call API
			deliveries, err := apiClient.ListPartnerAlertDeliveries(ctx, model.OrganizationId, limit)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, deliveries)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, partnerutils.OrganizationIdUsage)
	cmd.Flags().Int64(limitFlag, 0, "Number of deliveries to list, 1 to 100. If unset, 20")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	limit := flags.FlagToInt64Pointer(p, cmd, limitFlag)
	if limit != nil && (*limit < 1 || *limit > maxLimit) {
		return nil, &errors.FlagValidationError{
			Flag:    limitFlag,
			Details: fmt.Sprintf("must be between 1 and %d", maxLimit),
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

func outputResult(p *print.Printer, outputFormat string, deliveries []sdk.PartnerAlertDelivery) error {
	return p.OutputResult(outputFormat, deliveries, func() error {
		if len(deliveries) == 0 {
			p.Outputf("No alert deliveries found\n")
			return nil
		}

		table := tables.NewTable()
		table.SetHeader("CREATED", "EVENT", "CHANNEL", "STATUS", "ATTEMPTS", "SENT", "CUSTOMER", "PROJECT", "KIND", "LAST ERROR")

		for i := range deliveries {
			d := deliveries[i]
			table.AddRow(
				d.CreatedAt,
				d.Event,
				d.Channel,
				d.Status,
				d.Attempts,
				lbUtils.PtrString(d.SentAt, ""),
				lbUtils.PtrString(d.CustomerName, ""),
				lbUtils.PtrString(d.ProjectName, ""),
				lbUtils.PtrString(d.Kind, ""),
				lbUtils.PtrString(d.LastError, ""),
			)
		}

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
