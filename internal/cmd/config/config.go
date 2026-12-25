package config

import (
	"fmt"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/config/list"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/config/profile"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/config/set"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/config/unset"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Provides functionality for CLI configuration options",
		Long: fmt.Sprintf("%s\n%s\n\n%s\n%s\n%s",
			"Provides functionality for CLI configuration options.",
			`You can set and unset different configuration options via the "lionbackup-cli config set" and "lionbackup-cli config unset" commands.`,
			"Additionally, you can configure the CLI to use different profiles, each with its own configuration.",
			`Additional profiles can be configured via the "LIONBACKUP_CLI_PROFILE" environment variable or using the "lionbackup-cli config profile set PROFILE" and "lionbackup-cli config profile unset" commands.`,
			"The environment variable takes precedence over what is set via the commands.",
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(list.NewCmd(params))
	cmd.AddCommand(set.NewCmd(params))
	cmd.AddCommand(unset.NewCmd(params))
	cmd.AddCommand(profile.NewCmd(params))
}
