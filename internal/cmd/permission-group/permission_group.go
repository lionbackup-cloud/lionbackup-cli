package permissiongroup

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/permission-group/create"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/permission-group/delete"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/permission-group/describe"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/permission-group/list"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/permission-group/member"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/permission-group/update"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "permission-group",
		Short: "Manages permission groups",
		Long: fmt.Sprintf("%s\n%s\n%s",
			"Provides functionality for the permission groups of an organization.",
			"A permission group grants its members a project role (its level) on the projects it is bound to.",
			"An org-wide group is bound to no project and grants no project role.",
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(list.NewCmd(params))
	cmd.AddCommand(describe.NewCmd(params))
	cmd.AddCommand(create.NewCmd(params))
	cmd.AddCommand(update.NewCmd(params))
	cmd.AddCommand(delete.NewCmd(params))
	cmd.AddCommand(member.NewCmd(params))
}
