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
	organizationIdArg = "ORGANIZATION_ID"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("describe %s", organizationIdArg),
		Short: "Shows details of an organization",
		Long: fmt.Sprintf("%s\n%s",
			"Shows details of an organization: its status, your role, the payment method, the API allowlist in brief and the SEPA mandate, if one was ever granted.",
			"The mandate is shown as the API gives it, with the IBAN masked. Mandates are granted and revoked in the portal only.",
		),
		Args: args.SingleArg(organizationIdArg, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Get the details of the organization with ID xxx`,
				"$ lionbackup-cli organization describe xxx"),
			examples.NewExample(
				`Get the details of the organization with ID xxx in JSON format`,
				"$ lionbackup-cli organization describe xxx --output-format json"),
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
			resp, err := apiClient.GetOrganization(ctx, model.OrganizationId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, resp)
		},
	}

	return cmd
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	organizationId := inputArgs[0]

	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  organizationId,
	}

	p.DebugInputModel(model)

	return &model, nil
}

func outputResult(p *print.Printer, outputFormat string, organization *sdk.OrganizationDetail) error {
	if organization == nil {
		return fmt.Errorf("response not set")
	}

	return p.OutputResult(outputFormat, organization, func() error {
		apiAllowlist := ""
		if organization.APIAllowlist != nil {
			apiAllowlist = fmt.Sprintf("%d networks, enforced: %t", organization.APIAllowlist.Count, organization.APIAllowlist.Enforced)
		}

		table := tables.NewTable()
		table.AddRow("ID", organization.ID)
		table.AddSeparator()
		table.AddRow("NAME", organization.Name)
		table.AddSeparator()
		table.AddRow("STATUS", organization.Status)
		table.AddSeparator()
		table.AddRow("ROLE", organization.Role)
		table.AddSeparator()
		table.AddRow("PAYMENT METHOD", organization.PaymentMethod)
		table.AddSeparator()
		table.AddRow("API ALLOWLIST", apiAllowlist)

		if m := organization.SepaMandate; m != nil {
			table.AddSeparator()
			table.AddRow("SEPA MANDATE", m.Status)
			table.AddSeparator()
			table.AddRow("MANDATE REFERENCE", m.Reference)
			table.AddSeparator()
			table.AddRow("IBAN (MASKED)", m.IbanMasked)
			table.AddSeparator()
			table.AddRow("ACCOUNT HOLDER", m.AccountHolder)
			table.AddSeparator()
			table.AddRow("MANDATE GRANTED", lbUtils.PtrString(m.GrantedAt, ""))
			table.AddSeparator()
			table.AddRow("MANDATE REVOKED", lbUtils.PtrString(m.RevokedAt, ""))
		}

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
