package update

import (
	"context"
	"fmt"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/client"
	lbUtils "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	nameFlag             = "name"
	alertEmailFlag       = "alert-email"
	billingReferenceFlag = "billing-reference"
	anomalyDetectionFlag = "anomaly-detection"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	Name             *string
	AlertEmail       *string
	BillingReference *string
	AnomalyDetection *bool
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Updates a project",
		Long:  "Updates a project. An empty --alert-email or --billing-reference removes the value.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Rename the configured project`,
				"$ lionbackup-cli project update --name Office"),
			examples.NewExample(
				`Switch the anomaly detection on and remove the billing reference of the project with ID xxx`,
				`$ lionbackup-cli project update --project-id xxx --anomaly-detection --billing-reference ""`),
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

			prompt := fmt.Sprintf("Are you sure you want to update the project %q?", projectLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			resp, err := apiClient.UpdateProject(ctx, model.ProjectId, buildPayload(model))
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().String(nameFlag, "", "Project name (at most 100 characters)")
	cmd.Flags().String(alertEmailFlag, "", "E-mail address that receives the project's alerts")
	cmd.Flags().String(billingReferenceFlag, "", "Reference printed on the invoice (at most 200 characters)")
	cmd.Flags().Bool(anomalyDetectionFlag, false, "Whether the backup anomaly detection is on")
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &errors.ProjectIdError{}
	}

	name := flags.FlagToStringPointer(p, cmd, nameFlag)
	if name != nil && (*name == "" || utf8.RuneCountInString(*name) > 100) {
		return nil, &errors.FlagValidationError{
			Flag:    nameFlag,
			Details: "must have 1 to 100 characters",
		}
	}

	model := inputModel{
		GlobalFlagModel:  globalFlags,
		Name:             name,
		AlertEmail:       flags.FlagToStringPointer(p, cmd, alertEmailFlag),
		BillingReference: flags.FlagToStringPointer(p, cmd, billingReferenceFlag),
		AnomalyDetection: flags.FlagToBoolPointer(p, cmd, anomalyDetectionFlag),
	}

	if model.Name == nil && model.AlertEmail == nil && model.BillingReference == nil && model.AnomalyDetection == nil {
		return nil, &errors.EmptyUpdateError{}
	}

	p.DebugInputModel(model)

	return &model, nil
}

// buildPayload sends only what was set; an empty text clears the field.
func buildPayload(model *inputModel) map[string]any {
	payload := map[string]any{}

	if model.Name != nil {
		payload["name"] = *model.Name
	}

	if model.AlertEmail != nil {
		payload["alert_email"] = emptyAsNull(*model.AlertEmail)
	}

	if model.BillingReference != nil {
		payload["billing_reference"] = emptyAsNull(*model.BillingReference)
	}

	if model.AnomalyDetection != nil {
		payload["anomaly_detection"] = *model.AnomalyDetection
	}

	return payload
}

func emptyAsNull(s string) any {
	if s == "" {
		return nil
	}

	return s
}

func outputResult(p *print.Printer, outputFormat string, resp *sdk.Project) error {
	if resp == nil {
		return fmt.Errorf("response is empty")
	}

	return p.OutputResult(outputFormat, resp, func() error {
		p.Info("Updated project %q\n", resp.Name)
		return nil
	})
}
