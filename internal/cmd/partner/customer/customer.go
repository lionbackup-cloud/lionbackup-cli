package customer

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/customer/create"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/customer/end"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/customer/list"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "customer",
		Short: "Manages the partner's customers",
		Long: fmt.Sprintf("%s\n%s",
			"Provides functionality for the partner's customers.",
			"A customer is an organization linked to the partner, either by accepting an invitation or because the partner created it.",
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(create.NewCmd(params))
	cmd.AddCommand(end.NewCmd(params))
	cmd.AddCommand(list.NewCmd(params))
}
