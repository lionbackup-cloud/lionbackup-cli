package create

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
	organizationIdFlag           = "organization-id"
	nameFlag                     = "name"
	zoneFlag                     = "zone"
	alertEmailFlag               = "alert-email"
	billingReferenceFlag         = "billing-reference"
	immutableStorageFlag         = "immutable-storage"
	retentionDaysFlag            = "retention-days"
	autoDeleteAfterRetentionFlag = "auto-delete-after-retention"
	anomalyDetectionFlag         = "anomaly-detection"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId           string
	Name                     string
	Zone                     string
	AlertEmail               *string
	BillingReference         *string
	ImmutableStorage         *bool
	RetentionDays            *int64
	AutoDeleteAfterRetention *bool
	AnomalyDetection         *bool
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Creates a project",
		Long:  "Creates a project in an organization. The zone, which keeps the project's backups, cannot be changed later, nor can immutable storage.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Create a project "Office" in the zone de01-1 of the organization with ID xxx`,
				"$ lionbackup-cli project create --organization-id xxx --name Office --zone de01-1"),
			examples.NewExample(
				`Create a project with immutable storage and a retention of 30 days, alerting it@example.com`,
				"$ lionbackup-cli project create --organization-id xxx --name Office --zone de01-1 --immutable-storage --retention-days 30 --alert-email it@example.com"),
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

			zoneId, err := lbUtils.ResolveZoneID(ctx, apiClient, model.Zone)
			if err != nil {
				return err
			}

			prompt := fmt.Sprintf("Are you sure you want to create the project %q in the zone %q?", model.Name, model.Zone)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			resp, err := apiClient.CreateProject(ctx, model.OrganizationId, buildPayload(model, zoneId))
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")
	cmd.Flags().String(nameFlag, "", "Project name (at most 100 characters)")
	cmd.Flags().String(zoneFlag, "", `Zone that keeps the backups, by name (such as "de01-1") or ID, see "lionbackup-cli zone list"`)
	cmd.Flags().String(alertEmailFlag, "", "E-mail address that receives the project's alerts")
	cmd.Flags().String(billingReferenceFlag, "", "Reference printed on the invoice, such as a cost center (at most 200 characters)")
	cmd.Flags().Bool(immutableStorageFlag, false, "Store the backups immutably, so that nobody can delete them before the retention ends")
	cmd.Flags().Int64(retentionDaysFlag, 0, "Days the backups are kept with immutable storage. If unset, the platform default is used")
	cmd.Flags().Bool(autoDeleteAfterRetentionFlag, true, "Delete backups automatically once the retention has ended")
	cmd.Flags().Bool(anomalyDetectionFlag, false, "Switch the backup anomaly detection on from the start")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag, nameFlag, zoneFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	name := flags.FlagToStringValue(p, cmd, nameFlag)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return nil, &errors.FlagValidationError{
			Flag:    nameFlag,
			Details: "must have 1 to 100 characters",
		}
	}

	retentionDays := flags.FlagToInt64Pointer(p, cmd, retentionDaysFlag)
	if retentionDays != nil && *retentionDays < 1 {
		return nil, &errors.FlagValidationError{
			Flag:    retentionDaysFlag,
			Details: "must be greater than 0",
		}
	}

	model := inputModel{
		GlobalFlagModel:          globalFlags,
		OrganizationId:           flags.FlagToStringValue(p, cmd, organizationIdFlag),
		Name:                     name,
		Zone:                     flags.FlagToStringValue(p, cmd, zoneFlag),
		AlertEmail:               flags.FlagToStringPointer(p, cmd, alertEmailFlag),
		BillingReference:         flags.FlagToStringPointer(p, cmd, billingReferenceFlag),
		ImmutableStorage:         flags.FlagToBoolPointer(p, cmd, immutableStorageFlag),
		RetentionDays:            retentionDays,
		AutoDeleteAfterRetention: flags.FlagToBoolPointer(p, cmd, autoDeleteAfterRetentionFlag),
		AnomalyDetection:         flags.FlagToBoolPointer(p, cmd, anomalyDetectionFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

// buildPayload sends only what was set, so that the API's defaults apply.
func buildPayload(model *inputModel, zoneId string) map[string]any {
	payload := map[string]any{
		"name":                 model.Name,
		"availability_zone_id": zoneId,
	}

	if model.AlertEmail != nil {
		payload["alert_email"] = *model.AlertEmail
	}

	if model.BillingReference != nil {
		payload["billing_reference"] = *model.BillingReference
	}

	if model.ImmutableStorage != nil {
		payload["immutable_storage"] = *model.ImmutableStorage
	}

	if model.RetentionDays != nil {
		payload["retention_days"] = *model.RetentionDays
	}

	if model.AutoDeleteAfterRetention != nil {
		payload["auto_delete_after_retention"] = *model.AutoDeleteAfterRetention
	}

	if model.AnomalyDetection != nil {
		payload["anomaly_detection"] = *model.AnomalyDetection
	}

	return payload
}

func outputResult(p *print.Printer, model *inputModel, resp *sdk.Project) error {
	if resp == nil {
		return fmt.Errorf("response is empty")
	}

	if model.GlobalFlagModel == nil {
		return fmt.Errorf("globalflags are empty")
	}

	return p.OutputResult(model.OutputFormat, resp, func() error {
		p.Outputf("Created project %q in the organization with ID %q. Project ID: %s\n", resp.Name, model.OrganizationId, resp.ID)
		return nil
	})
}
