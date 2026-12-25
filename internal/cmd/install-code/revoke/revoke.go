package revoke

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
	codeIdArg = "CODE_ID"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	CodeId string
}

// result is the JSON output: whether this call revoked the code.
type result struct {
	Id      string `json:"id"`
	Revoked bool   `json:"revoked"`
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("revoke %s", codeIdArg),
		Short: "Revokes an installation code",
		Long: fmt.Sprintf("%s\n%s",
			"Revokes an open installation code, so that it can no longer be redeemed. A code that is redeemed, revoked or expired already stays as it is.",
			"A token the code already became keeps working: delete it with \"lionbackup-cli token delete\".",
		),
		Args: args.SingleArg(codeIdArg, lbUtils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Revoke the installation code with ID xxx of the configured project`,
				"$ lionbackup-cli install-code revoke xxx"),
			examples.NewExample(
				`Revoke the installation code with ID xxx of the project with ID yyy`,
				"$ lionbackup-cli install-code revoke xxx --project-id yyy"),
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

			prompt := fmt.Sprintf("Are you sure you want to revoke the installation code %q of the project %q?", model.CodeId, projectLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			revoked, err := apiClient.RevokeInstallCode(ctx, model.ProjectId, model.CodeId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model, revoked)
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
		CodeId:          inputArgs[0],
	}

	p.DebugInputModel(model)

	return &model, nil
}

func outputResult(p *print.Printer, model *inputModel, revoked bool) error {
	if model == nil || model.GlobalFlagModel == nil {
		return fmt.Errorf("input model is empty")
	}

	return p.OutputResult(model.OutputFormat, result{Id: model.CodeId, Revoked: revoked}, func() error {
		if revoked {
			p.Info("Revoked installation code %q\n", model.CodeId)
		} else {
			p.Info("The installation code %q was not open any more (redeemed, revoked or expired), nothing changed\n", model.CodeId)
		}

		return nil
	})
}
