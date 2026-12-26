package logout

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/auth"
	cliErr "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "logout",
		Short: "Logs the service account out of the lionbackup CLI",
		Long:  "Logs the service account out of the lionbackup CLI: removes its API key and access token from the keyring or the fallback file of the active profile. The key itself stays valid until it is revoked in the portal.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Log out of the lionbackup CLI.`,
				"$ lionbackup-cli auth logout"),
		),
		RunE: func(_ *cobra.Command, _ []string) error {
			err := auth.LogoutUser()

			var keyringErr *cliErr.KeyringCleanupError
			if errors.As(err, &keyringErr) && keyringErr.RemovedFromFile {
				params.Printer.Warn("%v\n", keyringErr)

				err = nil
			}

			if err != nil {
				return fmt.Errorf("log out failed: %w", err)
			}

			params.Printer.Info("Successfully logged out of the lionbackup CLI.\n")

			return nil
		},
	}

	return cmd
}
