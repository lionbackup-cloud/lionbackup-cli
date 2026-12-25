package apiallowlist

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/api-allowlist/describe"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/api-allowlist/set"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "api-allowlist",
		Short: "Manages the API allowlist of an organization",
		Long: fmt.Sprintf("%s\n%s",
			"Manages the API allowlist of an organization: while it is enforced, the lionbackup API answers requests for the organization only from the listed networks.",
			"The portal is not restricted by this list and stays reachable to correct it.",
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
