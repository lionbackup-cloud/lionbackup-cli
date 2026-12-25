package invitation

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/invitation/create"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/invitation/describe"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/invitation/list"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/invitation/revoke"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "invitation",
		Short: "Manages partner invitation links",
		Long: fmt.Sprintf("%s\n%s",
			"Provides functionality for the partner's invitation links.",
			"An invitation is a one-time code for one account, valid for 14 days. The owner of the customer organization accepts it and so links the organization to the partner.",
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(create.NewCmd(params))
	cmd.AddCommand(describe.NewCmd(params))
	cmd.AddCommand(list.NewCmd(params))
	cmd.AddCommand(revoke.NewCmd(params))
}
