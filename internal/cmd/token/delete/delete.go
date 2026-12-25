package delete

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/client"
	lbUtils "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
)

const (
	tokenIdArg = "TOKEN_ID"
)

// zoneSyncNote: the API revokes the token at once, but publishes the
// revocation to the storage zone, which refuses the token only once it has
// applied it (openapi.yaml deleteToken).
const zoneSyncNote = "The deletion is published to the project's storage zone, which refuses the token only once it has applied it: normally within seconds, later if the zone cannot be reached. Do not rely on the token being refused at once."

type inputModel struct {
	*globalflags.GlobalFlagModel
	TokenId string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("delete %s", tokenIdArg),
		Short: "Deletes a backup token",
		Long: fmt.Sprintf("%s\n%s",
			"Deletes (revokes) a backup token of a project. Computers that use it can no longer back up or restore with it.",
			zoneSyncNote,
		),
		Args: args.SingleArg(tokenIdArg, lbUtils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Delete the token with ID xxx of the configured project`,
				"$ lionbackup-cli token delete xxx"),
			examples.NewExample(
				`Delete the token with ID xxx of the project with ID yyy`,
				"$ lionbackup-cli token delete xxx --project-id yyy"),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			// Configure API client
			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			projectLabel, err := lbUtils.GetProjectName(ctx, apiClient, model.ProjectId)
			if err != nil {
				params.Printer.Debug(print.ErrorLevel, "get project name: %v", err)

				projectLabel = model.ProjectId
			}

			prompt := fmt.Sprintf("Are you sure you want to delete the token %q of the project %q? Computers that use it can no longer back up or restore with it.", model.TokenId, projectLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			err = apiClient.DeleteToken(ctx, model.ProjectId, model.TokenId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			params.Printer.Info("Deleted token %q of the project %q\n", model.TokenId, projectLabel)
			params.Printer.Warn("%s\n", zoneSyncNote)

			return nil
		},
	}

	return cmd
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &errors.ProjectIdError{}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		TokenId:         inputArgs[0],
	}

	p.DebugInputModel(model)

	return &model, nil
}
