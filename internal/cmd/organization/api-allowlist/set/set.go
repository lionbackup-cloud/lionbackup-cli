package set

import (
	"context"
	"fmt"
	"net"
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
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/tables"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	organizationIdFlag = "organization-id"
	networkFlag        = "network"
	enforcedFlag       = "enforced"
	revisionFlag       = "revision"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	Networks       []sdk.AllowlistNetwork
	EnforcedSet    bool
	Enforced       bool
	Revision       *int64
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set",
		Short: "Replaces the API allowlist of an organization",
		Long: fmt.Sprintf("%s\n%s\n%s\n%s",
			"Replaces the whole API allowlist of an organization and its switch in one step: networks not given are removed. Without --enforced the current switch is kept; --enforced=false switches the check off. Organization owners, admins and network members may change it.",
			`Each --network is a CIDR network, optionally followed by "=" and a description, such as "198.51.100.0/24=Office". A single address is written as /32 (IPv4) or /128 (IPv6).`,
			"The change is made only on the revision read before (--revision, or the current one); a list changed in the meantime is refused.",
			`Mind your own address: enforcing a list that does not contain the address your requests come from (CLIENT IP in "lionbackup-cli auth whoami") locks the API out for this organization at once, this CLI included. The portal stays reachable to correct the list.`,
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Enforce an office network and a CI runner for the organization with ID xxx`,
				`$ lionbackup-cli organization api-allowlist set --organization-id xxx --network "198.51.100.0/24=Office" --network "203.0.113.7/32=CI runner" --enforced`),
			examples.NewExample(
				`Switch the check off but keep the office network`,
				`$ lionbackup-cli organization api-allowlist set --organization-id xxx --network "198.51.100.0/24=Office" --enforced=false`),
			examples.NewExample(
				`Replace the list only if it is still at revision 3`,
				`$ lionbackup-cli organization api-allowlist set --organization-id xxx --network 198.51.100.0/24 --enforced --revision 3`),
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

			revision := model.Revision
			if revision == nil || !model.EnforcedSet {
				current, err := apiClient.GetAPIAllowlist(ctx, model.OrganizationId)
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

			clientIP := ""
			if model.Enforced {
				who, err := apiClient.Whoami(ctx)
				if err != nil {
					params.Printer.Debug(print.ErrorLevel, "get own address: %v", err)
				} else {
					clientIP = who.ClientIP
				}
			}

			err = params.Printer.PromptForConfirmation(buildPrompt(model, clientIP))
			if err != nil {
				return err
			}

			// Call API
			resp, err := apiClient.PutAPIAllowlist(ctx, model.OrganizationId, buildPayload(model), revision)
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
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")
	cmd.Flags().StringArray(networkFlag, nil, `Network as CIDR, optionally with a description: "CIDR" or "CIDR=description". Repeat the flag for each network`)
	cmd.Flags().Bool(enforcedFlag, false, "Enforce the list: the API then answers only requests from the listed networks. If unset, the current switch is kept; --enforced=false switches the check off")
	cmd.Flags().Int64(revisionFlag, 0, `Revision the change is meant for, as "api-allowlist describe" shows it. If unset, the current revision is read first`)

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	networks := []sdk.AllowlistNetwork{}

	for _, value := range flags.FlagToStringArrayValue(p, cmd, networkFlag) {
		network, err := parseNetwork(value)
		if err != nil {
			return nil, &errors.FlagValidationError{
				Flag:    networkFlag,
				Details: err.Error(),
			}
		}

		networks = append(networks, network)
	}

	enforcedSet := cmd.Flags().Changed(enforcedFlag)

	enforced := flags.FlagToBoolValue(p, cmd, enforcedFlag)
	if enforced && len(networks) == 0 {
		return nil, &errors.FlagValidationError{
			Flag:    networkFlag,
			Details: "an enforced list needs at least one network",
		}
	}

	revision := flags.FlagToInt64Pointer(p, cmd, revisionFlag)
	if revision != nil && *revision < 0 {
		return nil, &errors.FlagValidationError{
			Flag:    revisionFlag,
			Details: "must not be negative",
		}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		Networks:        networks,
		Enforced:        enforced,
		EnforcedSet:     enforcedSet,
		Revision:        revision,
	}

	p.DebugInputModel(model)

	return &model, nil
}

// parseNetwork reads "CIDR" or "CIDR=description". The API checks the rest
// (public, not too broad, no host bits) and names a refused entry by index.
func parseNetwork(value string) (sdk.AllowlistNetwork, error) {
	cidr, description, _ := strings.Cut(value, "=")
	cidr = strings.TrimSpace(cidr)

	_, _, err := net.ParseCIDR(cidr)
	if err != nil {
		return sdk.AllowlistNetwork{}, fmt.Errorf("%q is no CIDR network, such as 198.51.100.0/24 or 203.0.113.7/32", cidr)
	}

	network := sdk.AllowlistNetwork{Network: cidr}

	description = strings.TrimSpace(description)
	if description != "" {
		network.Description = &description
	}

	return network, nil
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

// buildPrompt warns before a list that would lock the caller out. clientIP is
// the address the API saw, "" when unknown.
func buildPrompt(model *inputModel, clientIP string) string {
	state := "not enforced"
	if model.Enforced {
		state = "enforced"
	}

	prompt := fmt.Sprintf("Are you sure you want to replace the API allowlist of the organization with ID %q with %d networks, %s?", model.OrganizationId, len(model.Networks), state)

	if !model.Enforced {
		return prompt
	}

	ip := net.ParseIP(clientIP)

	switch {
	case ip == nil:
		return prompt + ` An enforced list that does not contain your own address (CLIENT IP in "lionbackup-cli auth whoami") locks the API out for this organization at once, this CLI included; the portal stays reachable to correct the list.`
	case containsIP(model.Networks, ip):
		return prompt + fmt.Sprintf(" Your address %s is in the list.", clientIP)
	default:
		return prompt + fmt.Sprintf(" WARNING: your address %s is NOT in the list. Enforcing it locks the API out for this organization at once, this CLI included; only the portal can correct the list then.", clientIP)
	}
}

func containsIP(networks []sdk.AllowlistNetwork, ip net.IP) bool {
	for i := range networks {
		_, ipNet, err := net.ParseCIDR(networks[i].Network)
		if err == nil && ipNet.Contains(ip) {
			return true
		}
	}

	return false
}

func outputResult(p *print.Printer, outputFormat string, allowlist *sdk.Allowlist) error {
	if allowlist == nil {
		return fmt.Errorf("response is empty")
	}

	return p.OutputResult(outputFormat, allowlist, func() error {
		summary := tables.NewTable()
		summary.AddRow("ENFORCED", allowlist.Enforced)
		summary.AddSeparator()
		summary.AddRow("REVISION", allowlist.Revision)
		summary.AddSeparator()
		summary.AddRow("UPDATED", lbUtils.PtrString(allowlist.UpdatedAt, ""))

		networks := tables.NewTable()
		networks.SetTitle("Networks")
		networks.SetHeader("NETWORK", "DESCRIPTION")

		for i := range allowlist.Networks {
			n := allowlist.Networks[i]
			networks.AddRow(n.Network, lbUtils.PtrString(n.Description, ""))
		}

		if len(allowlist.Networks) == 0 {
			networks.AddRow("(none)", "")
		}

		err := tables.DisplayTables(p, []tables.Table{summary, networks})
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	})
}
