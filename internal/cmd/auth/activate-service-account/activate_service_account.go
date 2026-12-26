package activateserviceaccount

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/auth"
	cliErr "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/client"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	apiKeyFlag               = "api-key"
	onlyPrintAccessTokenFlag = "only-print-access-token" // #nosec G101
)

type inputModel struct {
	OnlyPrintAccessToken bool
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "activate-service-account",
		Short: "Authenticates using a service account",
		Long: fmt.Sprintf("%s\n%s\n%s",
			"Authenticates to the CLI using the API key of a service account.",
			"Subsequent commands will be authenticated using the service account. Create the service account and its API key in the portal under Developer.",
			"Without --api-key, the key is taken from the environment variable LIONBACKUP_API_KEY or from the credentials file ~/.lionbackup-cli/credentials.json (another path in LIONBACKUP_CREDENTIALS_PATH).",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Activate service account authentication with the API key read from a file`,
				"$ lionbackup-cli auth activate-service-account --api-key @./api-key.txt"),
			examples.NewExample(
				`Activate service account authentication and type the API key (hidden input on a terminal)`,
				"$ lionbackup-cli auth activate-service-account --api-key -"),
			examples.NewExample(
				`Only print an access token for the API key in LIONBACKUP_API_KEY. The access token can be stored in the environment variable LIONBACKUP_ACCESS_TOKEN to be used for all subsequent commands; it is valid for 15 minutes.`,
				"$ lionbackup-cli auth activate-service-account --only-print-access-token"),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			p := params.Printer

			model, err := parseInput(p, cmd, args)
			if err != nil {
				return err
			}

			key, err := resolveAPIKey(p, cmd)
			if err != nil {
				return err
			}

			apiClient, err := client.ConfigureClientWithKey(p, params.CliVersion, key)
			if err != nil {
				return err
			}

			accessToken, err := apiClient.AccessToken(ctx)
			if err != nil {
				p.Debug(print.ErrorLevel, "exchange API key: %v", err)

				if errors.Is(err, sdk.ErrKeyRefused) {
					return &cliErr.ActivateServiceAccountError{}
				}

				return cliErr.NewRequestFailedError(err)
			}

			if model.OnlyPrintAccessToken {
				// Only output is the access token
				p.Outputf("%s\n", accessToken)
				return nil
			}

			who, err := apiClient.Whoami(ctx)
			if err != nil {
				return cliErr.NewRequestFailedError(err)
			}

			err = auth.ActivateServiceAccount(key, who.ServiceAccount, who.OwnerEmail)
			if err != nil {
				return fmt.Errorf("store credentials: %w", err)
			}

			if path := auth.APIKeyFallbackFile(); path != "" {
				p.Warn("No keyring is available: the API key is stored base64-encoded, not encrypted, in %s (readable only by you). On servers and in CI jobs, prefer the environment variable LIONBACKUP_API_KEY.\n", path)
			}

			p.Outputf("You have been successfully authenticated to the lionbackup CLI!\nService account: %s\nOwner: %s\n", who.ServiceAccount, who.OwnerEmail)

			return nil
		},
	}
	configureFlags(cmd, params)

	return cmd
}

func configureFlags(cmd *cobra.Command, params *types.CmdParams) {
	apiKey := flags.SecretFlag(apiKeyFlag, params)
	cmd.Flags().Var(apiKey, apiKeyFlag, apiKey.Usage()+" The key is shown once, when the service account's key is created in the portal")
	cmd.Flags().Bool(onlyPrintAccessTokenFlag, false, "If this is set to true the credentials are not stored in either the keyring or a file")
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	model := inputModel{
		OnlyPrintAccessToken: flags.FlagToBoolValue(p, cmd, onlyPrintAccessTokenFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

// resolveAPIKey reads --api-key, or else looks in the environment and the
// credentials file.
func resolveAPIKey(p *print.Printer, cmd *cobra.Command) (string, error) {
	apiKey, err := flags.ResolveSecretFlag(p, cmd, apiKeyFlag)
	if err != nil {
		return "", err
	}

	var key string
	if apiKey != nil {
		key = strings.TrimSpace(*apiKey)
	} else {
		key, err = auth.FindAPIKey(p)
		if err != nil {
			return "", err
		}
	}

	if key == "" {
		return "", fmt.Errorf("no API key: pass --api-key @<file> or --api-key -, or set LIONBACKUP_API_KEY")
	}

	return key, nil
}
