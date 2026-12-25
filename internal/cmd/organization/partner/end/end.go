package end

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
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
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
		Use:   "end",
		Short: "Ends the link of an organization to its partner",
		Long: fmt.Sprintf("%s\n%s\n%s",
			"Ends the organization's link to its partner. Only the organization's owner may do this.",
			"The partner's technicians lose their access to the organization at once; billing through the partner ends with the current month.",
			"This is refused while the partner holds the organization (it created it and you have not taken it over yet): take the organization over in the portal first.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`End the partner link of the organization with ID xxx`,
				"$ lionbackup-cli organization partner end --organization-id xxx"),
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

			partnerLabel := "its partner"

			partner, err := apiClient.GetOrganizationPartner(ctx, model.OrganizationId)
			switch {
			case err != nil:
				params.Printer.Debug(print.ErrorLevel, "get organization partner: %v", err)
			case partner == nil:
				return fmt.Errorf("the organization with ID %q has no partner", model.OrganizationId)
			default:
				partnerLabel = fmt.Sprintf("the partner %q", partner.PartnerName)
			}

			prompt := fmt.Sprintf("Are you sure you want to end the link of the organization with ID %q to %s? The partner's technicians lose their access at once.", model.OrganizationId, partnerLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			err = apiClient.EndOrganizationPartner(ctx, model.OrganizationId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			params.Printer.Info("Ended the link of the organization with ID %q to %s\n", model.OrganizationId, partnerLabel)

			return nil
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
