package organization

import (
	"fmt"

	"github.com/spf13/cobra"

	apiallowlist "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/api-allowlist"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/describe"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/list"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/member"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/partner"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "organization",
		Short: "Manages organizations",
		Long: fmt.Sprintf("%s\n%s",
			"Manages organizations.",
			"An organization holds the projects, the members and their roles, the partner link and the API allowlist.",
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(list.NewCmd(params))
	cmd.AddCommand(describe.NewCmd(params))
	cmd.AddCommand(member.NewCmd(params))
	cmd.AddCommand(partner.NewCmd(params))
	cmd.AddCommand(apiallowlist.NewCmd(params))
}
