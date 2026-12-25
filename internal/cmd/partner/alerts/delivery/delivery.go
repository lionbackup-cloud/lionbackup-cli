package delivery

import (
	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/alerts/delivery/list"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delivery",
		Short: "Shows how the partner's alerts were delivered",
		Long:  "Provides functionality for the deliveries of the partner's alerts and test alerts to its targets.",
		Args:  args.NoArgs,
		Run:   utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(list.NewCmd(params))
}
