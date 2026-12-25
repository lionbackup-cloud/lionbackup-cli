package member

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/partner/member/add"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/partner/member/list"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/partner/member/remove"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "member",
		Short: "Manages the partner's technicians in an organization",
		Long: fmt.Sprintf("%s\n%s",
			"Manages which technicians of the organization's partner are let into the organization (the partner group).",
			`A technician holds the role "partner", which grants nothing on its own: release projects to them through a permission group.`,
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
	cmd.AddCommand(remove.NewCmd(params))
}
