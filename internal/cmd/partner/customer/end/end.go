package end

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
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

const (
	customerOrgIdArg   = "CUSTOMER_ORG_ID"
	organizationIdFlag = partnerutils.OrganizationIdFlag
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	CustomerOrgId  string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("end %s", customerOrgIdArg),
		Short: "Ends the link to a customer",
		Long: fmt.Sprintf("%s\n%s\n%s",
			"Ends the partner's link to a customer organization. The partner's technicians lose access to it at once; billing through the link ends with the current month.",
			"The customer organization stays: it is the customer's.",
			"Not possible for an organization the partner created and still holds: its link ends once the customer has taken it over, or with the organization when it is closed.",
		),
		Args: args.SingleArg(customerOrgIdArg, utils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`End the link of the partner organization with ID xxx to the customer organization with ID yyy`,
				"$ lionbackup-cli partner customer end yyy --organization-id xxx"),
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

			prompt := fmt.Sprintf("Are you sure you want to end the link to the customer organization with ID %q? Your technicians lose access to it at once, and billing through the link ends with this month.", model.CustomerOrgId)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			err = apiClient.EndPartnerCustomer(ctx, model.OrganizationId, model.CustomerOrgId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			params.Printer.Info("Ended the link to the customer organization with ID %q\n", model.CustomerOrgId)

			return nil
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

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		CustomerOrgId:   inputArgs[0],
	}

	p.DebugInputModel(model)

	return &model, nil
}
