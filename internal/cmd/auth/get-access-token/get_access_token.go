package getaccesstoken

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/client"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"

	cliErr "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get-access-token",
		Short: "Prints a short-lived access token.",
		Long:  "Prints a short-lived access token which can be used e.g. for API calls. It is valid for 15 minutes.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Print a short-lived access token`,
				"$ lionbackup-cli auth get-access-token"),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			accessToken, err := apiClient.AccessToken(context.Background())
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get access token: %v", err)
				return &cliErr.AuthError{}
			}

			switch model.OutputFormat {
			case print.JSONOutputFormat:
				details, err := json.MarshalIndent(map[string]string{
					"access_token": accessToken,
				}, "", "  ")
				if err != nil {
					return fmt.Errorf("marshal access token: %w", err)
				}

				params.Printer.Outputln(string(details))

				return nil
			default:
				params.Printer.Outputln(accessToken)

				return nil
			}
		},
	}

	// hide project id flag from help command because it could mislead users
	cmd.SetHelpFunc(func(command *cobra.Command, strings []string) {
		_ = command.Flags().MarkHidden(globalflags.ProjectIdFlag) // nolint:errcheck // there's no chance to handle the error here
		command.Parent().HelpFunc()(command, strings)
	})

	return cmd
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
	}

	p.DebugInputModel(model)

	return &model, nil
}
