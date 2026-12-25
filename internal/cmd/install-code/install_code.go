package installcode

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/install-code/create"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/install-code/describe"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/install-code/list"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/install-code/revoke"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "install-code",
		Short: "Manages installation codes",
		Long: fmt.Sprintf("%s\n%s",
			"Provides functionality for the installation codes of a project.",
			"The lionbackup Wizard redeems an installation code once for a write token, so nobody has to carry the token to the computer.",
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
	cmd.AddCommand(describe.NewCmd(params))
	cmd.AddCommand(revoke.NewCmd(params))
}
