package add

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
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	organizationIdFlag = "organization-id"
	emailFlag          = "email"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	Email          string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Lets a technician of the partner into an organization",
		Long: fmt.Sprintf("%s\n%s",
			"Puts a technician of the organization's partner into the organization's partner group. The address must belong to a member of the organization's active partner.",
			`The technician then holds the role "partner", which grants nothing on its own: release projects to them through a permission group. Organization owners and admins may add technicians.`,
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Let the partner's technician tech@example.com into the organization with ID xxx`,
				"$ lionbackup-cli organization partner member add --organization-id xxx --email tech@example.com"),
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

			prompt := fmt.Sprintf("Are you sure you want to let the partner's technician %q into the organization with ID %q?", model.Email, model.OrganizationId)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			resp, err := apiClient.AddPartnerTechnician(ctx, model.OrganizationId, model.Email)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")
	cmd.Flags().Var(flags.EmailFlag(), emailFlag, "E-mail address of the partner's technician")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag, emailFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		Email:           flags.FlagToStringValue(p, cmd, emailFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

func outputResult(p *print.Printer, model *inputModel, technician *sdk.PartnerTechnician) error {
	if technician == nil {
		return fmt.Errorf("response is empty")
	}

	if model.GlobalFlagModel == nil {
		return fmt.Errorf("globalflags are empty")
	}

	return p.OutputResult(model.OutputFormat, technician, func() error {
		p.Outputf("Added the technician %q to the organization with ID %q. User ID: %d\n", technician.Email, model.OrganizationId, technician.ID)
		p.Outputf("Release projects to them through a permission group.\n")
		return nil
	})
}
