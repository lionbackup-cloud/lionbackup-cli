package create

import (
	"context"
	"fmt"
	"strings"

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
	osFlag                 = "os"
	validDaysFlag          = "valid-days"
	usageCountLimitFlag    = "usage-count-limit"
	rateLimitPerMinuteFlag = "rate-limit-per-minute"
	rateLimitPerHourFlag   = "rate-limit-per-hour"

	defaultValidDays = 1
	maxValidDays     = 7
)

// operatingSystems are spelled as the API wants them; the flag takes any case.
var operatingSystems = []string{"Windows", "Linux"}

type inputModel struct {
	*globalflags.GlobalFlagModel
	OperatingSystem    string
	ValidDays          int64
	UsageCountLimit    *int64
	RateLimitPerMinute *int64
	RateLimitPerHour   *int64
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Creates an installation code",
		Long: fmt.Sprintf("%s\n%s\n%s",
			"Creates an installation code for a project. The lionbackup Wizard redeems it once for a write token with the limits given here.",
			"The code and the download link of the Wizard, which carries the code, are shown only once, in the answer to this command.",
			"A code a partner's technician created is revoked when that partner's access to the organization ends.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Create an installation code for a Windows computer in the configured project`,
				"$ lionbackup-cli install-code create --os windows"),
			examples.NewExample(
				`Create an installation code for a Linux server in the project with ID xxx, valid for three days`,
				"$ lionbackup-cli install-code create --project-id xxx --os linux --valid-days 3"),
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

			prompt := fmt.Sprintf("Are you sure you want to create a %s installation code for the project %q?", model.OperatingSystem, projectLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			resp, err := apiClient.CreateInstallCode(ctx, model.ProjectId, buildPayload(model))
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, projectLabel, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	flags.StringEnumFlag(osFlag, operatingSystems, "Operating system of the computer, case ignored",
		flags.StringEnumIgnoreCase[string]()).Register(cmd.Flags())
	cmd.Flags().Int64(validDaysFlag, defaultValidDays, fmt.Sprintf("Days the code can be redeemed (1 to %d)", maxValidDays))
	cmd.Flags().Int64(usageCountLimitFlag, 0, "How often the resulting token may be used. If unset, there is no limit")
	cmd.Flags().Int64(rateLimitPerMinuteFlag, 0, "Uses of the resulting token allowed per minute. If unset, there is no limit")
	cmd.Flags().Int64(rateLimitPerHourFlag, 0, "Uses of the resulting token allowed per hour. If unset, there is no limit")

	err := flags.MarkFlagsRequired(cmd, osFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &errors.ProjectIdError{}
	}

	validDays := flags.FlagWithDefaultToInt64Value(p, cmd, validDaysFlag)
	if validDays < 1 || validDays > maxValidDays {
		return nil, &errors.FlagValidationError{
			Flag:    validDaysFlag,
			Details: fmt.Sprintf("must be between 1 and %d", maxValidDays),
		}
	}

	limits := map[string]*int64{}
	for _, flag := range []string{usageCountLimitFlag, rateLimitPerMinuteFlag, rateLimitPerHourFlag} {
		value := flags.FlagToInt64Pointer(p, cmd, flag)
		if value != nil && *value < 1 {
			return nil, &errors.FlagValidationError{
				Flag:    flag,
				Details: "must be greater than 0",
			}
		}

		limits[flag] = value
	}

	model := inputModel{
		GlobalFlagModel:    globalFlags,
		OperatingSystem:    canonicalOS(flags.FlagToStringValue(p, cmd, osFlag)),
		ValidDays:          validDays,
		UsageCountLimit:    limits[usageCountLimitFlag],
		RateLimitPerMinute: limits[rateLimitPerMinuteFlag],
		RateLimitPerHour:   limits[rateLimitPerHourFlag],
	}

	p.DebugInputModel(model)

	return &model, nil
}

// canonicalOS turns the flag's value, which the enum flag lower-cases, into the
// API's spelling (Windows, Linux).
func canonicalOS(value string) string {
	for _, os := range operatingSystems {
		if strings.EqualFold(os, value) {
			return os
		}
	}

	return value
}

// buildPayload sends the limits only when set, so that "no limit" applies.
func buildPayload(model *inputModel) map[string]any {
	payload := map[string]any{
		"operating_system": model.OperatingSystem,
		"valid_days":       model.ValidDays,
	}

	if model.UsageCountLimit != nil {
		payload["usage_count_limit"] = *model.UsageCountLimit
	}

	if model.RateLimitPerMinute != nil {
		payload["rate_limit_per_minute"] = *model.RateLimitPerMinute
	}

	if model.RateLimitPerHour != nil {
		payload["rate_limit_per_hour"] = *model.RateLimitPerHour
	}

	return payload
}

func outputResult(p *print.Printer, outputFormat, projectLabel string, resp *sdk.InstallCode) error {
	if resp == nil {
		return fmt.Errorf("response is empty")
	}

	return p.OutputResult(outputFormat, resp, func() error {
		p.Outputf("Created %s installation code for the project %q. Code ID: %s\n", resp.OperatingSystem, projectLabel, resp.ID)
		p.Outputf("Code:     %s\n", resp.Code)
		p.Outputf("Download: %s\n", resp.DownloadURL)
		p.Outputf("Expires:  %s UTC\n", resp.ExpiresAt)
		p.Warn("This is the only time the code and the download link are shown. Note them now, they cannot be shown again.\n")

		return nil
	})
}
