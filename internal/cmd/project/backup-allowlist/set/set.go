package set

import (
	"context"
	stdErrors "errors"
	"fmt"
	"net"
	"strings"
	"time"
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
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/spinner"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	networkFlag          = "network"
	enforcedFlag         = "enforced"
	revisionFlag         = "revision"
	zoneReadyTimeoutFlag = "zone-ready-timeout"

	defaultZoneReadyTimeout = 60 * time.Second

	// maxNetworks and maxDescriptionLength are the API's limits
	// (openapi.yaml ApiAllowlistInput).
	maxNetworks          = 50
	maxDescriptionLength = 100
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	Networks         []sdk.AllowlistNetwork
	EnforcedSet      bool
	Enforced         bool
	Revision         *int64
	ZoneReadyTimeout time.Duration
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set",
		Short: "Replaces the backup allowlist of a project",
		Long: fmt.Sprintf("%s\n%s\n%s\n%s\n%s",
			"Replaces the whole backup allowlist of a project and its switch in one step: networks not given are removed. Without --enforced the current switch is kept; --enforced=false switches the check off.",
			"While the list is enforced, the project's storage zone takes backups only from a listed network. Mind the computers that back up: a list without their addresses refuses their next backup.",
			"A network is public, given in CIDR notation or as a single address, optionally followed by =DESCRIPTION.",
			"The change is made only on the revision read before (--revision, or the current one); a list changed in the meantime is refused.",
			"The storage zone applies the change, usually within a second. The command waits for that, at most --zone-ready-timeout; with --async it does not wait.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Allow backups of the configured project only from the office network and a branch address`,
				`$ lionbackup-cli project backup-allowlist set --enforced --network "198.51.100.0/24=Office" --network "203.0.113.7=Branch"`),
			examples.NewExample(
				`Switch the check off, keeping the office network on the list`,
				`$ lionbackup-cli project backup-allowlist set --network "198.51.100.0/24=Office" --enforced=false`),
			examples.NewExample(
				`Clear the list of the project with ID xxx, only if it is still at revision 4`,
				"$ lionbackup-cli project backup-allowlist set --project-id xxx --enforced=false --revision 4"),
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

			revision := model.Revision
			if revision == nil || !model.EnforcedSet {
				current, err := apiClient.GetBackupAllowlist(ctx, model.ProjectId)
				if err != nil {
					return errors.NewRequestFailedError(err)
				}

				if revision == nil {
					revision = &current.Revision
				}

				err = keepEnforced(model, current.Enforced)
				if err != nil {
					return err
				}
			}

			prompt := fmt.Sprintf("Are you sure you want to replace the backup allowlist of the project %q (revision %d) with %d network(s), enforced: %t?",
				projectLabel, *revision, len(model.Networks), model.Enforced)
			if model.Enforced {
				prompt += " Computers backing up from any other address will be refused."
			}

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			resp, err := apiClient.PutBackupAllowlist(ctx, model.ProjectId, buildPayload(model), revision)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			// Wait for the zone. The list is written already, so a failed wait
			// is a warning.
			if !model.Async && resp.ZoneReady != nil && !*resp.ZoneReady {
				var waited *sdk.Allowlist

				waited, err = spinner.Run2(params.Printer, "Waiting for the storage zone to apply the backup allowlist", func() (*sdk.Allowlist, error) {
					return apiClient.WaitBackupAllowlistZoneReady(ctx, model.ProjectId, resp, model.ZoneReadyTimeout)
				})
				if waited != nil {
					resp = waited
				}

				switch {
				case err == nil:
				case stdErrors.Is(err, sdk.ErrZoneSyncTimeout):
					params.Printer.Warn("The storage zone has not applied revision %d within %s. It applies it shortly; check ZONE READY with \"lionbackup-cli project backup-allowlist describe\".\n", resp.Revision, model.ZoneReadyTimeout)
				default:
					params.Printer.Warn("Could not check whether the storage zone has applied the backup allowlist: %v\n", err)
				}
			}

			return outputResult(params.Printer, model, projectLabel, resp)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().StringArray(networkFlag, nil, "Network allowed to back up, as CIDR or single address, optionally with =DESCRIPTION (repeatable)")
	cmd.Flags().Bool(enforcedFlag, false, "Enforce the list: the storage zone takes backups only from a listed network. If unset, the current switch is kept; --enforced=false switches the check off")
	cmd.Flags().Int64(revisionFlag, 0, "Revision the change is meant for, as \"backup-allowlist describe\" shows it. If unset, the current revision is read first")
	cmd.Flags().Duration(zoneReadyTimeoutFlag, defaultZoneReadyTimeout, "How long to wait for the storage zone to apply the list")
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)
	if globalFlags.ProjectId == "" {
		return nil, &errors.ProjectIdError{}
	}

	networks, err := parseNetworks(flags.FlagToStringArrayValue(p, cmd, networkFlag))
	if err != nil {
		return nil, &errors.FlagValidationError{
			Flag:    networkFlag,
			Details: err.Error(),
		}
	}

	enforcedSet := cmd.Flags().Changed(enforcedFlag)

	enforced := flags.FlagToBoolValue(p, cmd, enforcedFlag)
	if enforced && len(networks) == 0 {
		return nil, &errors.FlagValidationError{
			Flag:    enforcedFlag,
			Details: fmt.Sprintf("needs at least one --%s", networkFlag),
		}
	}

	revision := flags.FlagToInt64Pointer(p, cmd, revisionFlag)
	if revision != nil && *revision < 0 {
		return nil, &errors.FlagValidationError{
			Flag:    revisionFlag,
			Details: "must not be negative",
		}
	}

	timeout, err := cmd.Flags().GetDuration(zoneReadyTimeoutFlag)
	if err != nil || timeout <= 0 {
		return nil, &errors.FlagValidationError{
			Flag:    zoneReadyTimeoutFlag,
			Details: "must be a positive duration, such as 60s or 2m",
		}
	}

	model := inputModel{
		GlobalFlagModel:  globalFlags,
		Networks:         networks,
		Enforced:         enforced,
		EnforcedSet:      enforcedSet,
		Revision:         revision,
		ZoneReadyTimeout: timeout,
	}

	p.DebugInputModel(model)

	return &model, nil
}

// parseNetworks parses the --network values, "CIDR" or "CIDR=description"; a
// single address stands for itself. The API checks the rest (public, not too
// broad, no duplicates).
func parseNetworks(values []string) ([]sdk.AllowlistNetwork, error) {
	if len(values) > maxNetworks {
		return nil, fmt.Errorf("at most %d networks, got %d", maxNetworks, len(values))
	}

	networks := make([]sdk.AllowlistNetwork, 0, len(values))

	for _, value := range values {
		network, description, _ := strings.Cut(value, "=")
		network = strings.TrimSpace(network)

		_, _, err := net.ParseCIDR(network)
		if err != nil && net.ParseIP(network) == nil {
			return nil, fmt.Errorf("%q is no network in CIDR notation (such as 203.0.113.0/24) nor a single address", network)
		}

		entry := sdk.AllowlistNetwork{Network: network}

		description = strings.TrimSpace(description)
		if description != "" {
			if utf8.RuneCountInString(description) > maxDescriptionLength {
				return nil, fmt.Errorf("the description of %q has more than %d characters", network, maxDescriptionLength)
			}

			entry.Description = &description
		}

		networks = append(networks, entry)
	}

	return networks, nil
}

// keepEnforced takes over the current switch when --enforced was not given, so
// that changing the networks never switches the check off by accident.
func keepEnforced(model *inputModel, current bool) error {
	if model.EnforcedSet {
		return nil
	}

	model.Enforced = current
	if current && len(model.Networks) == 0 {
		return &errors.FlagValidationError{
			Flag:    networkFlag,
			Details: "the list is enforced and needs at least one network; give --enforced=false to clear it",
		}
	}

	return nil
}

func buildPayload(model *inputModel) sdk.AllowlistInput {
	networks := model.Networks
	if networks == nil {
		networks = []sdk.AllowlistNetwork{}
	}

	return sdk.AllowlistInput{
		Enforced: model.Enforced,
		Networks: networks,
	}
}

func outputResult(p *print.Printer, model *inputModel, projectLabel string, resp *sdk.Allowlist) error {
	if resp == nil {
		return fmt.Errorf("response is empty")
	}

	if model == nil || model.GlobalFlagModel == nil {
		return fmt.Errorf("input model is empty")
	}

	return p.OutputResult(model.OutputFormat, resp, func() error {
		p.Outputf("Set the backup allowlist of the project %q: %d network(s), enforced: %t, revision %d\n",
			projectLabel, len(resp.Networks), resp.Enforced, resp.Revision)

		if model.Async && resp.ZoneReady != nil && !*resp.ZoneReady {
			p.Info("The storage zone applies the change shortly. Check ZONE READY with \"lionbackup-cli project backup-allowlist describe\".\n")
		}

		return nil
	})
}
