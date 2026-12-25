package logo

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/logo/remove"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/logo/set"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "logo",
		Short: "Manages the partner logo",
		Long: fmt.Sprintf("%s\n%s",
			"Provides functionality for the partner logo.",
			"The lionbackup Wizard shows the logo next to the partner's name. Packages already handed out keep their logo.",
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(set.NewCmd(params))
	cmd.AddCommand(remove.NewCmd(params))
}
