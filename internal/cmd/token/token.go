package token

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/token/create"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/token/delete"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/token/list"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "token",
		Short: "Manages backup tokens",
		Long: fmt.Sprintf("%s\n%s",
			"Provides functionality for the backup tokens of a project.",
			"A write token lets a computer back up into the project, a read token lets it restore from it.",
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(list.NewCmd(params))
	cmd.AddCommand(create.NewCmd(params))
	cmd.AddCommand(delete.NewCmd(params))
}
