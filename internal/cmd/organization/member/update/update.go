package update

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
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	userIdArg = "USER_ID"

	organizationIdFlag = "organization-id"
	roleFlag           = "role"
)

var roles = []string{"owner", "admin", "writer", "reader", "billing", "auditor", "network", "member"}

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	UserId         int64
	Role           string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("update %s", userIdArg),
		Short: "Changes the organization role of a member",
		Long: fmt.Sprintf("%s\n%s\n%s",
			"Changes the organization role of a member. Only an organization owner may change roles, so that no admin can make anyone owner.",
			`The last owner keeps the role. The role "member" grants nothing on its own. Technicians of the organization's partner are managed with "lionbackup-cli organization partner member".`,
			`The user ID is the ID that "lionbackup-cli organization member list" shows.`,
		),
		Args: args.SingleArg(userIdArg, lbUtils.ValidateUserID),
		Example: examples.Build(
			examples.NewExample(
				`Make the user with ID 42 an admin of the organization with ID xxx`,
				"$ lionbackup-cli organization member update 42 --organization-id xxx --role admin"),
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

			prompt := fmt.Sprintf("Are you sure you want to change the role of the user with ID %d in the organization with ID %q to %s?", model.UserId, model.OrganizationId, model.Role)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			resp, err := apiClient.UpdateMember(ctx, model.OrganizationId, model.UserId, model.Role)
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
	flags.StringEnumFlag(roleFlag, roles, "New organization role").Register(cmd.Flags())

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag, roleFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	userId, err := lbUtils.ParseUserID(inputArgs[0])
	if err != nil {
		return nil, &errors.ArgValidationError{
			Arg:     userIdArg,
			Details: err.Error(),
		}
	}

	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		UserId:          userId,
		Role:            flags.FlagToStringValue(p, cmd, roleFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

func outputResult(p *print.Printer, outputFormat string, member *sdk.Member) error {
	if member == nil {
		return fmt.Errorf("response is empty")
	}

	return p.OutputResult(outputFormat, member, func() error {
		p.Info("Changed the role of %q (user ID %d) to %s\n", lbUtils.PtrString(member.Email, ""), member.ID, member.Role)
		return nil
	})
}
