package create

import (
	"context"
	stdErrors "errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/client"
	lbUtils "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/spinner"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	typeFlag               = "type"
	osFlag                 = "os"
	usageCountLimitFlag    = "usage-count-limit"
	rateLimitPerMinuteFlag = "rate-limit-per-minute"
	rateLimitPerHourFlag   = "rate-limit-per-hour"
	zoneReadyTimeoutFlag   = "zone-ready-timeout"

	defaultZoneReadyTimeout = 60 * time.Second
)

var (
	tokenTypes = []string{"read", "write"}
	// operatingSystems are spelled as the API wants them; the flag takes any case.
	operatingSystems = []string{"Linux", "Windows", "macOS"}
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	Type               string
	OperatingSystem    *string
	UsageCountLimit    *int64
	RateLimitPerMinute *int64
	RateLimitPerHour   *int64
	ZoneReadyTimeout   time.Duration
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Creates a backup token",
		Long: fmt.Sprintf("%s\n%s\n%s\n%s",
			"Creates a backup token for a project. A write token lets a computer back up into the project, a read token lets it restore from it.",
			"The secret is shown only once, in the answer to this command: store it right away, it cannot be shown again.",
			"A new token only works once the project's storage zone has confirmed it, usually within a second. The command waits for that, at most --zone-ready-timeout; with --async it does not wait.",
			"If --os is not set, the API records the token for Linux.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Create a write token for a Windows computer in the configured project`,
				"$ lionbackup-cli token create --type write --os windows"),
			examples.NewExample(
				`Create a read token for restores in the project with ID xxx, usable at most 5 times`,
				"$ lionbackup-cli token create --project-id xxx --type read --usage-count-limit 5"),
			examples.NewExample(
				`Create a write token and store its secret from the JSON output`,
				"$ lionbackup-cli token create --type write --os linux --assume-yes --output-format json | jq -r .secret"),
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

			prompt := fmt.Sprintf("Are you sure you want to create a %s token for the project %q?", model.Type, projectLabel)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			resp, err := createToken(ctx, params.Printer, apiClient, model)
			if err != nil {
				return err
			}

			return outputResult(params.Printer, model, projectLabel, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

// tokenCreator is the part of the API client this command uses; *sdk.Client
// implements it.
type tokenCreator interface {
	CreateToken(ctx context.Context, projectID string, in map[string]any) (*sdk.CreatedToken, error)
	WaitZoneReady(ctx context.Context, projectID, tokenID string, timeout time.Duration) (time.Duration, error)
}

// createToken creates the token and waits for its zone. Once the request is sent
// the token may exist, and its secret comes only in this one answer. So the first
// interrupt (Ctrl-C) ends every pause, but neither that request nor the program; a
// second one ends that too.
func createToken(ctx context.Context, p *print.Printer, apiClient tokenCreator, model *inputModel) (*sdk.CreatedToken, error) {
	interruptible, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	cancelNotice := context.AfterFunc(interruptible, func() {
		stop()
		p.Noticeln("\nInterrupted. If the token is being created already, its secret is still shown; press Ctrl-C again to stop at once.")
	})
	defer cancelNotice()

	resp, err := apiClient.CreateToken(sdk.FinishRequest(interruptible), model.ProjectId, buildPayload(model))
	if err != nil {
		if interruptible.Err() != nil && stdErrors.Is(err, context.Canceled) {
			return nil, fmt.Errorf("interrupted, no token was created")
		}

		return nil, errors.NewRequestFailedError(err)
	}

	if resp == nil {
		return nil, fmt.Errorf("the API answered without the token")
	}

	if model.Async || resp.ZoneReady == nil || *resp.ZoneReady {
		return resp, nil
	}

	// The token exists already, so a failed wait is a warning: the secret must be
	// shown in any case.
	err = spinner.Run(p, "Waiting for the storage zone to confirm the token", func() error {
		_, err := apiClient.WaitZoneReady(interruptible, model.ProjectId, resp.ID, model.ZoneReadyTimeout)
		return err
	})

	switch {
	case err == nil:
		resp.ZoneReady = utils.Ptr(true)
	case stdErrors.Is(err, sdk.ErrZoneSyncTimeout):
		p.Warn("The storage zone has not confirmed the token within %s. It may need a moment before a backup with it works; check ZONE READY with \"lionbackup-cli token list\".\n", model.ZoneReadyTimeout)
	case interruptible.Err() != nil:
		p.Warn("Stopped waiting for the storage zone. Check ZONE READY with \"lionbackup-cli token list\" before a backup with the token.\n")
	default:
		p.Warn("Could not check whether the storage zone has confirmed the token: %v\n", err)
	}

	return resp, nil
}

func configureFlags(cmd *cobra.Command) {
	flags.StringEnumFlag(typeFlag, tokenTypes, "Token type: write to back up, read to restore").Register(cmd.Flags())
	flags.StringEnumFlag(osFlag, operatingSystems, "Operating system of the computer that uses the token, case ignored. If unset, the API uses Linux",
		flags.StringEnumIgnoreCase[string]()).Register(cmd.Flags())
	cmd.Flags().Int64(usageCountLimitFlag, 0, "How often the token may be used. If unset, there is no limit")
	cmd.Flags().Int64(rateLimitPerMinuteFlag, 0, "Uses allowed per minute. If unset, there is no limit")
	cmd.Flags().Int64(rateLimitPerHourFlag, 0, "Uses allowed per hour. If unset, there is no limit")
	cmd.Flags().Duration(zoneReadyTimeoutFlag, defaultZoneReadyTimeout, "How long to wait for the storage zone to confirm the token")

	err := flags.MarkFlagsRequired(cmd, typeFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &errors.ProjectIdError{}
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

	timeout, err := cmd.Flags().GetDuration(zoneReadyTimeoutFlag)
	if err != nil || timeout <= 0 {
		return nil, &errors.FlagValidationError{
			Flag:    zoneReadyTimeoutFlag,
			Details: "must be a positive duration, such as 60s or 2m",
		}
	}

	model := inputModel{
		GlobalFlagModel:    globalFlags,
		Type:               flags.FlagToStringValue(p, cmd, typeFlag),
		OperatingSystem:    canonicalOS(flags.FlagToStringPointer(p, cmd, osFlag)),
		UsageCountLimit:    limits[usageCountLimitFlag],
		RateLimitPerMinute: limits[rateLimitPerMinuteFlag],
		RateLimitPerHour:   limits[rateLimitPerHourFlag],
		ZoneReadyTimeout:   timeout,
	}

	p.DebugInputModel(model)

	return &model, nil
}

// canonicalOS turns the flag's value, which the enum flag lower-cases, into the
// API's spelling (Linux, Windows, macOS).
func canonicalOS(value *string) *string {
	if value == nil {
		return nil
	}

	for _, os := range operatingSystems {
		if strings.EqualFold(os, *value) {
			return utils.Ptr(os)
		}
	}

	return value
}

// buildPayload sends only what was set, so that the API's defaults apply.
func buildPayload(model *inputModel) map[string]any {
	payload := map[string]any{
		"type": model.Type,
	}

	if model.OperatingSystem != nil {
		payload["operating_system"] = *model.OperatingSystem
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

func outputResult(p *print.Printer, model *inputModel, projectLabel string, resp *sdk.CreatedToken) error {
	if resp == nil {
		return fmt.Errorf("response is empty")
	}

	if model == nil || model.GlobalFlagModel == nil {
		return fmt.Errorf("input model is empty")
	}

	return p.OutputResult(model.OutputFormat, resp, func() error {
		p.Outputf("Created %s token for the project %q. Token ID: %s\n", resp.Type, projectLabel, resp.ID)
		p.Outputf("Secret: %s\n", resp.Secret)
		p.Warn("This is the only time the secret is shown. Store it now, it cannot be shown again.\n")

		if resp.ZoneReady != nil && !*resp.ZoneReady && model.Async {
			p.Info("The token works once the storage zone has confirmed it, usually within a second. Check ZONE READY with \"lionbackup-cli token list\".\n")
		}

		return nil
	})
}
