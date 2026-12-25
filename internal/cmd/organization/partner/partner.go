package partner

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/partner/accept"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/partner/describe"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/partner/end"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization/partner/member"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "partner",
		Short: "Manages the partner of an organization",
		Long: fmt.Sprintf("%s\n%s",
			"Manages the link of an organization to its lionbackup partner, as the customer: accept a partner's invitation, see or end the link, and decide which of the partner's technicians are let in.",
			`A partner organization manages its own side with "lionbackup-cli partner".`,
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(describe.NewCmd(params))
	cmd.AddCommand(accept.NewCmd(params))
	cmd.AddCommand(end.NewCmd(params))
	cmd.AddCommand(member.NewCmd(params))
}
