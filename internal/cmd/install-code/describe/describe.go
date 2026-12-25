package describe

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
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/tables"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	codeIdArg = "CODE_ID"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	CodeId string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("describe %s", codeIdArg),
		Short: "Shows details of an installation code",
		Long:  "Shows the state and the last four characters of an installation code, never the code itself. Times are UTC.",
		Args:  args.SingleArg(codeIdArg, lbUtils.ValidateUUID),
		Example: examples.Build(
			examples.NewExample(
				`Get the details of the installation code with ID xxx of the configured project`,
				"$ lionbackup-cli install-code describe xxx"),
			examples.NewExample(
				`Get the details of the installation code with ID xxx of the project with ID yyy in JSON format`,
				"$ lionbackup-cli install-code describe xxx --project-id yyy --output-format json"),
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

			// Call API
			resp, err := apiClient.GetInstallCode(ctx, model.ProjectId, model.CodeId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, resp)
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

// limit renders an optional limit of the resulting token.
func limit(value *int64) string {
	if value == nil {
		return "unlimited"
	}

	return fmt.Sprintf("%d", *value)
}

func outputResult(p *print.Printer, outputFormat string, code *sdk.InstallCodeInfo) error {
	if code == nil {
		return fmt.Errorf("response not set")
	}

	return p.OutputResult(outputFormat, code, func() error {
		table := tables.NewTable()
		table.AddRow("ID", code.ID)
		table.AddSeparator()
		table.AddRow("PROJECT ID", code.ProjectID)
		table.AddSeparator()
		table.AddRow("CODE", "…"+code.CodeHint)
		table.AddSeparator()
		table.AddRow("OS", code.OperatingSystem)
		table.AddSeparator()
		table.AddRow("STATE", code.State)
		table.AddSeparator()
		table.AddRow("CREATED", code.CreatedAt)
		table.AddSeparator()
		table.AddRow("EXPIRES", code.ExpiresAt)
		table.AddSeparator()
		table.AddRow("REDEEMED", lbUtils.PtrString(code.RedeemedAt, ""))
		table.AddSeparator()
		table.AddRow("REVOKED", lbUtils.PtrString(code.RevokedAt, ""))
		table.AddSeparator()
		table.AddRow("USAGE COUNT LIMIT", limit(code.UsageCountLimit))
		table.AddSeparator()
		table.AddRow("RATE LIMIT PER MINUTE", limit(code.RateLimitPerMinute))
		table.AddSeparator()
		table.AddRow("RATE LIMIT PER HOUR", limit(code.RateLimitPerHour))

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
