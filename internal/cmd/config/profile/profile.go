package profile

import (
	"fmt"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/config/profile/create"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/config/profile/delete"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/config/profile/export"
	importProfile "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/config/profile/import"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/config/profile/list"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/config/profile/set"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/config/profile/unset"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profile",
		Short: "Manage the CLI configuration profiles",
		Long: fmt.Sprintf("%s\n%s\n%s\n%s",
			"Manage the CLI configuration profiles.",
			`The profile to be used can be managed via the "LIONBACKUP_CLI_PROFILE" environment variable or using the "lionbackup-cli config profile set PROFILE" and "lionbackup-cli config profile unset" commands.`,
			"The environment variable takes precedence over what is set via the commands.",
			"When no profile is set, the default profile is used.",
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(set.NewCmd(params))
	cmd.AddCommand(unset.NewCmd(params))
	cmd.AddCommand(create.NewCmd(params))
	cmd.AddCommand(list.NewCmd(params))
	cmd.AddCommand(delete.NewCmd(params))
	cmd.AddCommand(importProfile.NewCmd(params))
	cmd.AddCommand(export.NewCmd(params))
}
