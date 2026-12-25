package member

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/member/add"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/member/list"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/member/remove"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/member/update"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "member",
		Short: "Manages organization members",
		Long: fmt.Sprintf("%s\n%s",
			"Manages the members of an organization and their organization roles.",
			`A member is a registered lionbackup user. The role "member" grants nothing until a permission group or another organization role does.`,
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(list.NewCmd(params))
	cmd.AddCommand(add.NewCmd(params))
	cmd.AddCommand(update.NewCmd(params))
	cmd.AddCommand(remove.NewCmd(params))
}
