package wizardpackage

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/wizardpackage/download"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "wizard-package",
		Short: "Provides the partner's lionbackup Wizard package",
		Long: fmt.Sprintf("%s\n%s",
			"Provides functionality for the partner's lionbackup Wizard package.",
			"The package is a ZIP with the published lionbackup Wizard, the partner's signed branding and its logo; the Wizard shows the partner's name, contact and logo.",
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(download.NewCmd(params))
}
