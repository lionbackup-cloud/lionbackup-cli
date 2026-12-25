package describe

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
	organizationIdFlag = "organization-id"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "describe",
		Short: "Shows the partner of an organization",
		Long: fmt.Sprintf("%s\n%s",
			"Shows the organization's open link to a partner: its status, how to reach the partner, the billing mode and dates.",
			`"Partner held" means the partner created the organization and its customer has not taken it over yet. Without a partner, nothing is shown (null in JSON).`,
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Show the partner of the organization with ID xxx`,
				"$ lionbackup-cli organization partner describe --organization-id xxx"),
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
			resp, err := apiClient.GetOrganizationPartner(ctx, model.OrganizationId)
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

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

// outputResult takes nil for an organization without a partner, which the API
// answers as such.
func outputResult(p *print.Printer, outputFormat string, partner *sdk.OrganizationPartner) error {
	return p.OutputResult(outputFormat, partner, func() error {
		if partner == nil {
			p.Outputf("The organization has no partner\n")
			return nil
		}

		table := tables.NewTable()
		table.AddRow("LINK ID", partner.LinkID)
		table.AddSeparator()
		table.AddRow("STATUS", partner.Status)
		table.AddSeparator()
		table.AddRow("PARTNER", partner.PartnerName)
		table.AddSeparator()
		table.AddRow("PARTNER ORGANIZATION ID", partner.PartnerOrgID)
		table.AddSeparator()
		table.AddRow("CONTACT PHONE", lbUtils.PtrString(partner.ContactPhone, ""))
		table.AddSeparator()
		table.AddRow("CONTACT EMAIL", lbUtils.PtrString(partner.ContactEmail, ""))
		table.AddSeparator()
		table.AddRow("CONTACT URL", lbUtils.PtrString(partner.ContactURL, ""))
		table.AddSeparator()
		table.AddRow("BILLING MODE", partner.BillingMode)
		table.AddSeparator()
		table.AddRow("BILLING FROM", lbUtils.PtrString(partner.BillingFrom, ""))
		table.AddSeparator()
		table.AddRow("BILLING UNTIL", lbUtils.PtrString(partner.BillingUntil, ""))
		table.AddSeparator()
		table.AddRow("CREATED VIA", partner.CreatedVia)
		table.AddSeparator()
		table.AddRow("ACCEPTED", lbUtils.PtrString(partner.AcceptedAt, ""))
		table.AddSeparator()
		table.AddRow("ENDED", lbUtils.PtrString(partner.EndedAt, ""))
		table.AddSeparator()
		table.AddRow("PARTNER HELD", partner.PartnerHeld)

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
