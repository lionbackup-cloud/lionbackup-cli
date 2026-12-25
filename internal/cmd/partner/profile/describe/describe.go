package describe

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
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "describe",
		Short: "Shows the partner profile",
		Long:  "Shows the display name and the contact the partner's customers see, and whether a logo is set.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Show the profile of the partner organization with ID xxx`,
				"$ lionbackup-cli partner profile describe --organization-id xxx"),
			examples.NewExample(
				`Show the profile in JSON format`,
				"$ lionbackup-cli partner profile describe --organization-id xxx --output-format json"),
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
			resp, err := apiClient.GetPartnerProfile(ctx, model.OrganizationId)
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

func outputResult(p *print.Printer, outputFormat string, profile *sdk.PartnerProfile) error {
	if profile == nil {
		return fmt.Errorf("response not set")
	}

	return p.OutputResult(outputFormat, profile, func() error {
		table := tables.NewTable()
		table.AddRow("ORGANIZATION ID", profile.OrganizationID)
		table.AddSeparator()
		table.AddRow("DISPLAY NAME", profile.DisplayName)
		table.AddSeparator()
		table.AddRow("CONTACT PHONE", lbUtils.PtrString(profile.ContactPhone, ""))
		table.AddSeparator()
		table.AddRow("CONTACT EMAIL", lbUtils.PtrString(profile.ContactEmail, ""))
		table.AddSeparator()
		table.AddRow("CONTACT URL", lbUtils.PtrString(profile.ContactURL, ""))
		table.AddSeparator()
		table.AddRow("PARTNER SINCE", lbUtils.PtrString(profile.PartnerSince, ""))
		table.AddSeparator()
		table.AddRow("LOGO SHA-256", lbUtils.PtrString(profile.LogoSHA256, "no logo"))

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
