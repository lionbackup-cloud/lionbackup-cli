package member

import (
	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/permission-group/member/add"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/permission-group/member/remove"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "member",
		Short: "Manages the members of a permission group",
		Long:  "Adds members of the organization to a permission group and removes them from it. A user is given by the numeric user ID the organization's member list shows.",
		Args:  args.NoArgs,
		Run:   utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(add.NewCmd(params))
	cmd.AddCommand(remove.NewCmd(params))
}
