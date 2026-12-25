package backupallowlist

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/project/backup-allowlist/describe"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/project/backup-allowlist/set"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "backup-allowlist",
		Short: "Manages the backup allowlist of a project",
		Long: fmt.Sprintf("%s\n%s\n%s",
			"Provides functionality for the backup allowlist of a project: the networks its computers may back up from.",
			"While the list is enforced, the project's storage zone takes backups only from a listed network, and the lionbackup Wizard redeems installation codes only there.",
			"It does not restrict the API; that is the organization's API allowlist.",
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(describe.NewCmd(params))
	cmd.AddCommand(set.NewCmd(params))
}
