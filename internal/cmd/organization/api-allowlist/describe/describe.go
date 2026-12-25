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
		Short: "Shows the API allowlist of an organization",
		Long: fmt.Sprintf("%s\n%s",
			"Shows the API allowlist of an organization: whether it is enforced, its revision and its networks.",
			`Readable by every organization role except "member" and "partner". While the list is enforced, this request too must come from a listed network.`,
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Show the API allowlist of the organization with ID xxx`,
				"$ lionbackup-cli organization api-allowlist describe --organization-id xxx"),
			examples.NewExample(
				`Show it in JSON format`,
				"$ lionbackup-cli organization api-allowlist describe --organization-id xxx --output-format json"),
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
			resp, err := apiClient.GetAPIAllowlist(ctx, model.OrganizationId)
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

func outputResult(p *print.Printer, outputFormat string, allowlist *sdk.Allowlist) error {
	if allowlist == nil {
		return fmt.Errorf("response not set")
	}

	return p.OutputResult(outputFormat, allowlist, func() error {
		summary := tables.NewTable()
		summary.AddRow("ENFORCED", allowlist.Enforced)
		summary.AddSeparator()
		summary.AddRow("REVISION", allowlist.Revision)
		summary.AddSeparator()
		summary.AddRow("UPDATED", lbUtils.PtrString(allowlist.UpdatedAt, ""))

		networks := tables.NewTable()
		networks.SetTitle("Networks")
		networks.SetHeader("NETWORK", "DESCRIPTION")

		for i := range allowlist.Networks {
			n := allowlist.Networks[i]
			networks.AddRow(n.Network, lbUtils.PtrString(n.Description, ""))
		}

		if len(allowlist.Networks) == 0 {
			networks.AddRow("(none)", "")
		}

		err := tables.DisplayTables(p, []tables.Table{summary, networks})
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
