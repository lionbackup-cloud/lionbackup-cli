package alerts

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/alerts/delivery"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/alerts/describe"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/alerts/test"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/alerts/update"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "alerts",
		Short: "Manages where the partner's alerts go",
		Long: fmt.Sprintf("%s\n%s",
			"Provides functionality for the partner's alert targets.",
			"An alert that opens or resolves on a project a technician of the partner has a release for goes as a mail to the alert addresses and as a signed POST to the webhook.",
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(describe.NewCmd(params))
	cmd.AddCommand(update.NewCmd(params))
	cmd.AddCommand(test.NewCmd(params))
	cmd.AddCommand(delivery.NewCmd(params))
}
