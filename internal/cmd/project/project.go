package project

import (
	"fmt"

	"github.com/spf13/cobra"

	backupallowlist "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/project/backup-allowlist"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/project/close"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/project/create"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/project/describe"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/project/list"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/project/update"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "Manages projects",
		Long: fmt.Sprintf("%s\n%s",
			"Provides functionality for projects.",
			"A project belongs to an organization and keeps the backups of its computers in one zone.",
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(create.NewCmd(params))
	cmd.AddCommand(update.NewCmd(params))
	cmd.AddCommand(close.NewCmd(params))
	cmd.AddCommand(describe.NewCmd(params))
	cmd.AddCommand(list.NewCmd(params))
	cmd.AddCommand(backupallowlist.NewCmd(params))
}
