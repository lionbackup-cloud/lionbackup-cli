package close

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
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "close",
		Short: "Closes a project",
		Long: fmt.Sprintf("%s\n%s",
			"Closes a project, as the portal does: the project's write tokens are revoked at once, so no computer can back up into it any more.",
			"Read tokens keep working while backups remain in their retention. A project cannot be deleted through the API.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Close the configured project`,
				"$ lionbackup-cli project close"),
			examples.NewExample(
				`Close the project with ID xxx`,
				"$ lionbackup-cli project close --project-id xxx"),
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

			prompt := fmt.Sprintf("Are you sure you want to close the project %q? Its write tokens are revoked at once.", projectLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			project, err := apiClient.CloseProject(ctx, model.ProjectId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, projectLabel, project)
		},
	}

	return cmd
}

func outputResult(p *print.Printer, outputFormat, projectLabel string, project *sdk.Project) error {
	return p.OutputResult(outputFormat, project, func() error {
		p.Info("Closed project %q\n", projectLabel)
		p.Warn("%s", fmt.Sprintf("%s\n%s\n",
			"If this was your default project, consider configuring a new project ID by running:",
			"  $ lionbackup-cli config set --project-id <PROJECT_ID>",
		))

		return nil
	})
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &errors.ProjectIdError{}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
	}

	p.DebugInputModel(model)

	return &model, nil
}
