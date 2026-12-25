package list

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/partnerutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/client"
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
		Use:   "list",
		Short: "Lists the partner documents you may download",
		Long: fmt.Sprintf("%s\n%s\n%s",
			"Lists the documents of the partner program you may download: the partner's own, and per active customer those about that customer.",
			"The data processing agreements and the confidentiality undertaking are for owners and admins; a customer's documents need access inside that customer's organization.",
			"A draft is a template not yet legally reviewed; its PDF is marked as a draft.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`List the documents of the partner organization with ID xxx`,
				"$ lionbackup-cli partner document list --organization-id xxx"),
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
			resp, err := apiClient.ListPartnerDocuments(ctx, model.OrganizationId)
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

// details describes what a document's kind adds: the AVV chain variant or
// the periods a backup evidence can cover.
func details(d *sdk.PartnerDocument) string {
	var parts []string
	if d.Variant != nil {
		parts = append(parts, "variant "+*d.Variant)
	}

	if len(d.Periods) > 0 {
		days := make([]string, 0, len(d.Periods))
		for _, period := range d.Periods {
			days = append(days, strconv.FormatInt(period, 10))
		}

		parts = append(parts, "--days "+strings.Join(days, "|"))
	}

	return strings.Join(parts, ", ")
}

func outputResult(p *print.Printer, outputFormat string, docs *sdk.PartnerDocuments) error {
	if docs == nil {
		return fmt.Errorf("response not set")
	}

	return p.OutputResult(outputFormat, docs, func() error {
		if !docs.Available {
			p.Warn("The PDFs cannot be built right now (available: false); try the download again later.\n")
		}

		if len(docs.Documents) == 0 && len(docs.Customers) == 0 {
			p.Outputf("No documents found\n")
			return nil
		}

		table := tables.NewTable()
		table.SetHeader("KIND", "CUSTOMER", "CUSTOMER ORG ID", "TEMPLATE", "DRAFT", "DETAILS")

		for i := range docs.Documents {
			d := &docs.Documents[i]
			table.AddRow(d.Kind, "", "", d.TemplateVersion, d.Draft, details(d))
		}

		for i := range docs.Customers {
			c := &docs.Customers[i]
			for j := range c.Documents {
				d := &c.Documents[j]
				table.AddRow(d.Kind, c.CustomerName, c.CustomerOrgID, d.TemplateVersion, d.Draft, details(d))
			}
		}

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
