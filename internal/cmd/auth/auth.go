package auth

import (
	"github.com/spf13/cobra"

	activateserviceaccount "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/auth/activate-service-account"
	getaccesstoken "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/auth/get-access-token"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/auth/logout"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/auth/whoami"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Authenticates the lionbackup CLI",
		Long:  "Authenticates in the lionbackup CLI.",
		Args:  args.NoArgs,
		Run:   utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(logout.NewCmd(params))
	cmd.AddCommand(activateserviceaccount.NewCmd(params))
	cmd.AddCommand(getaccesstoken.NewCmd(params))
	cmd.AddCommand(whoami.NewCmd(params))
}
