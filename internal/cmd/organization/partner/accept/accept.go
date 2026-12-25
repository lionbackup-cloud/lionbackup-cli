package accept

import (
	"context"
	"fmt"
	"strings"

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
	codeFlag           = "code"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	Code           string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "accept",
		Short: "Accepts a partner's invitation for an organization",
		Long: fmt.Sprintf("%s\n%s\n%s",
			"Links the organization to the partner whose invitation code is given. Only the organization's owner may accept, and only when the invitation was made out to the e-mail address of the service account's owner.",
			"The link is active at once, but gives the partner no access yet: add the partner's technicians with \"lionbackup-cli organization partner member add\" and release projects to them through a permission group.",
			"The code has the form XXXX-XXXX-XXXX-XXXX; dashes, spaces and case do not matter.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Accept the partner invitation with the code ABCD-EFGH-JKLM-NPQR for the organization with ID xxx`,
				"$ lionbackup-cli organization partner accept --organization-id xxx --code ABCD-EFGH-JKLM-NPQR"),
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

			prompt := fmt.Sprintf("Are you sure you want to link the organization with ID %q to the partner who sent this invitation code?", model.OrganizationId)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			resp, err := apiClient.AcceptPartnerInvitation(ctx, model.OrganizationId, model.Code)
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
	cmd.Flags().String(codeFlag, "", "Invitation code the partner gave you")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag, codeFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	code := strings.TrimSpace(flags.FlagToStringValue(p, cmd, codeFlag))
	if code == "" {
		return nil, &errors.FlagValidationError{
			Flag:    codeFlag,
			Details: "must not be empty",
		}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		Code:            code,
	}

	// The code links an organization to a partner: keep it out of the debug log.
	debugModel := model
	debugModel.Code = "<hidden>"
	p.DebugInputModel(debugModel)

	return &model, nil
}

func outputResult(p *print.Printer, model *inputModel, partner *sdk.OrganizationPartner) error {
	if partner == nil {
		return fmt.Errorf("response is empty")
	}

	if model.GlobalFlagModel == nil {
		return fmt.Errorf("globalflags are empty")
	}

	return p.OutputResult(model.OutputFormat, partner, func() error {
		p.Outputf("Linked the organization with ID %q to the partner %q.\n", model.OrganizationId, partner.PartnerName)
		p.Outputf("The partner has no access yet. Add its technicians with:\n  $ lionbackup-cli organization partner member add --organization-id %s --email <EMAIL>\n", model.OrganizationId)
		return nil
	})
}
