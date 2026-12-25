package partner

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/alerts"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/conditions"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/customer"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/document"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/invitation"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/logo"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/profile"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/wizardpackage"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "partner",
		Short: "Manages a partner organization",
		Long: fmt.Sprintf("%s\n%s",
			"Provides functionality for the partner side of the lionbackup partner program: profile and logo, invitations, customers, conditions, alerts, documents and the lionbackup Wizard package.",
			"Every command takes the partner organization with --organization-id and is for its owners and admins, unless the command says otherwise.",
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(profile.NewCmd(params))
	cmd.AddCommand(logo.NewCmd(params))
	cmd.AddCommand(invitation.NewCmd(params))
	cmd.AddCommand(customer.NewCmd(params))
	cmd.AddCommand(conditions.NewCmd(params))
	cmd.AddCommand(alerts.NewCmd(params))
	cmd.AddCommand(document.NewCmd(params))
	cmd.AddCommand(wizardpackage.NewCmd(params))
}
