package remove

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
)

const (
	organizationIdFlag = partnerutils.OrganizationIdFlag
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
}

// result is the JSON output: whether there was a logo to remove.
type result struct {
	Removed bool `json:"removed"`
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove",
		Short: "Removes the partner logo",
		Long: fmt.Sprintf("%s\n%s",
			"Removes the partner logo. The lionbackup Wizard shows the partner without a logo from the next package on; packages already handed out keep it.",
			"Without a logo, nothing changes.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Remove the logo of the partner organization with ID xxx`,
				"$ lionbackup-cli partner logo remove --organization-id xxx"),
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

			prompt := fmt.Sprintf("Are you sure you want to remove the logo of the partner organization with ID %q?", model.OrganizationId)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			removed, err := apiClient.RemovePartnerLogo(ctx, model.OrganizationId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model, removed)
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

func outputResult(p *print.Printer, model *inputModel, removed bool) error {
	if model == nil || model.GlobalFlagModel == nil {
		return fmt.Errorf("input model is empty")
	}

	return p.OutputResult(model.OutputFormat, result{Removed: removed}, func() error {
		if removed {
			p.Info("Removed the logo of the partner organization with ID %q\n", model.OrganizationId)
		} else {
			p.Info("The partner organization with ID %q has no logo\n", model.OrganizationId)
		}

		return nil
	})
}
