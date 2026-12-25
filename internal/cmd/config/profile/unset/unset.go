package unset

import (
	"fmt"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/auth"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"

	"github.com/spf13/cobra"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "unset",
		Short: "Unset the current active CLI configuration profile",
		Long: fmt.Sprintf("%s\n%s",
			"Unset the current active CLI configuration profile.",
			"When no profile is set, the default profile will be used.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Unset the currently active configuration profile. The default profile will be used.`,
				"$ lionbackup-cli config profile unset"),
		),
		RunE: func(_ *cobra.Command, _ []string) error {
			err := config.UnsetProfile(params.Printer)
			if err != nil {
				return fmt.Errorf("unset profile: %w", err)
			}

			params.Printer.Info("Profile unset successfully. The default profile will be used.\n")

			flow, err := auth.GetAuthFlow()
			if err != nil {
				params.Printer.Debug(print.WarningLevel, "both keyring and text file storage failed to find a valid authentication flow for the active profile")
				params.Printer.Warn("The default profile is not authenticated, please authenticate using the 'lionbackup-cli auth activate-service-account' command.\n")
				return nil
			}

			params.Printer.Debug(print.DebugLevel, "found valid authentication flow for active profile: %s", flow)

			return nil
		},
	}

	return cmd
}
