package set

import (
	"fmt"
	"slices"
	"strings"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

const (
	allowedUrlDomainFlag    = "allowed-url-domain"
	apiCustomEndpointFlag   = "api-custom-endpoint"
	tokenCustomEndpointFlag = "token-custom-endpoint"
)

type inputModel struct {
	// If true, projectId has been set
	ProjectIdSet bool
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set",
		Short: "Sets CLI configuration options",
		Long: fmt.Sprintf("%s\n%s\n%s\n%s\n%s",
			"Sets CLI configuration options.",
			"Every flag given to this command is saved in the active profile, --assume-yes included. Values from environment variables are not.",
			"All of the configuration options can be set using an environment variable, which takes precedence over what is configured using this command.",
			`The environment variable is the name of the flag, with underscores ("_") instead of dashes ("-") and the "LIONBACKUP_" prefix.`,
			"Example: to set the project ID you can set the environment variable LIONBACKUP_PROJECT_ID.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Set a project ID in your active configuration. This project ID will be used by every command (unless overridden by the "LIONBACKUP_PROJECT_ID" environment variable)`,
				"$ lionbackup-cli config set --project-id xxx"),
			examples.NewExample(
				`Use the API and the token endpoint of another environment in the active configuration profile`,
				"$ lionbackup-cli config set --api-custom-endpoint https://api.dev.lionbackup.cloud/api/v1 --token-custom-endpoint https://authentik.dev.lionbackup.cloud/application/o/token/"),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			if model.ProjectIdSet {
				params.Printer.Debug(print.DebugLevel, "project ID set to %q", viper.GetString(config.ProjectIdKey))
			}

			settings := settingsFromFlags(cmd)
			if len(settings) == 0 {
				return nil
			}

			err = config.Update(settings, nil)
			if err != nil {
				return fmt.Errorf("write config to file: %w", err)
			}

			if settings[config.AssumeYesKey] == true {
				profile, err := config.GetProfile()
				if err != nil {
					return fmt.Errorf("get profile: %w", err)
				}

				params.Printer.Warn("From now on, no command asks for confirmation in the profile %q. To undo this, run:\n  $ lionbackup-cli config unset --assume-yes\n", profile)
			}

			return nil
		},
	}
	configureFlags(cmd)
	cmd.SetHelpTemplate( // Slightly modified help template to merge the command level Flags and Global Flags in a single section
		`Usage:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

Aliases:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Examples:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}{{$cmds := .Commands}}{{if eq (len .Groups) 0}}

Available Commands:{{range $cmds}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{else}}{{range $group := .Groups}}

{{.Title}}{{range $cmds}}{{if (and (eq .GroupID $group.ID) (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if not .AllChildCommandsHaveGroup}}

Additional Commands:{{range $cmds}}{{if (and (eq .GroupID "") (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Flags:
{{.Flags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}

Additional help topics:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}
`)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().String(allowedUrlDomainFlag, "", `Domain name, used for the verification of the custom endpoints and of the URLs given to the "lionbackup-cli curl" command`)
	cmd.Flags().String(apiCustomEndpointFlag, "", "lionbackup API base URL, used in calls to this API (default "+config.APIEndpointDefault+")")
	cmd.Flags().String(tokenCustomEndpointFlag, "", "Custom token endpoint, which is used to exchange the service account's API key for access tokens (default "+config.TokenEndpointDefault+")")

	err := viper.BindPFlag(config.AllowedUrlDomainKey, cmd.Flags().Lookup(allowedUrlDomainFlag))
	cobra.CheckErr(err)
	err = viper.BindPFlag(config.APICustomEndpointKey, cmd.Flags().Lookup(apiCustomEndpointFlag))
	cobra.CheckErr(err)
	err = viper.BindPFlag(config.TokenCustomEndpointKey, cmd.Flags().Lookup(tokenCustomEndpointFlag))
	cobra.CheckErr(err)
}

// settingsFromFlags returns the configuration options given as flags, by their
// key in the config file.
func settingsFromFlags(cmd *cobra.Command) map[string]any {
	settings := map[string]any{}

	cmd.Flags().Visit(func(f *pflag.Flag) {
		key := strings.ReplaceAll(f.Name, "-", "_")
		if slices.Contains(config.ConfigKeys, key) {
			settings[key] = viper.Get(key)
		}
	})

	return settings
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	// values.FlagToStringPointer pulls the projectId from passed flags
	// globalflags.Parse uses the flags, and fallsback to config file
	// To check if projectId was passed, we use the first rather than the second
	projectIdFromFlag := flags.FlagToStringPointer(p, cmd, globalflags.ProjectIdFlag)
	projectIdSet := projectIdFromFlag != nil

	allowedUrlDomainFromFlag := flags.FlagToStringPointer(p, cmd, allowedUrlDomainFlag)

	allowedUrlDomainFlagValue := flags.FlagToStringValue(p, cmd, allowedUrlDomainFlag)
	if allowedUrlDomainFromFlag != nil && allowedUrlDomainFlagValue == "" {
		p.Warn("The allowed URL domain is set to empty. All URLs will be accepted regardless of their domain.\n")
	}

	// The token endpoint receives the service account's API key: only accept
	// endpoints of the allowed domain, as for the curl command.
	for _, flag := range []string{apiCustomEndpointFlag, tokenCustomEndpointFlag} {
		value := flags.FlagToStringValue(p, cmd, flag)
		if value == "" {
			continue
		}

		err := utils.ValidateURLDomain(value)
		if err != nil {
			return nil, &errors.FlagValidationError{
				Flag:    flag,
				Details: err.Error(),
			}
		}
	}

	model := inputModel{
		ProjectIdSet: projectIdSet,
	}

	p.DebugInputModel(model)

	return &model, nil
}
