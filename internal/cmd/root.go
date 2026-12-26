package cmd

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/auth"
	configCmd "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/curl"
	installcode "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/install-code"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/organization"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner"
	permissiongroup "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/permission-group"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/project"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/token"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/zone"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
)

func NewRootCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:               "lionbackup-cli",
		Short:             "Manage lionbackup resources using the command line",
		Long:              "Manage lionbackup organizations, projects, tokens and partner resources using the command line.\nTo back up a computer, use the lionbackup client or the lionbackup Wizard instead.",
		Args:              args.NoArgs,
		SilenceErrors:     true, // Error is beautified in a custom way before being printed
		SilenceUsage:      true,
		DisableAutoGenTag: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			p := params.Printer
			globalFlags := globalflags.Parse(p, cmd)
			p.Verbosity = print.Level(globalFlags.Verbosity)
			p.AssumeYes = globalFlags.AssumeYes

			err := globalflags.Validate()
			if err != nil {
				if !worksWithInvalidSettings(cmd) {
					return err
				}

				// Not Warn: it prints nothing while the verbosity is the invalid setting.
				p.Noticef("%s %v\n", print.YellowBold("Warning:"), err)
			}

			// Not the arguments themselves: some flags take a code or a URL with
			// a token in it. The commands print what they parsed, with those hidden.
			p.Debug(print.DebugLevel, "command: %s, flags: %s", cmd.CommandPath(), print.BuildDebugStrFromSlice(setFlags(cmd)))

			configFilePath := viper.ConfigFileUsed()
			p.Debug(print.DebugLevel, "configuration is persisted and read from: %s", configFilePath)

			profileSet, activeProfile, configMethod, err := config.GetConfiguredProfile()
			if err != nil {
				return fmt.Errorf("get configured profile: %w", err)
			}

			p.Debug(print.DebugLevel, "read configuration profile %q via %s", profileSet, configMethod)

			if activeProfile != profileSet {
				if configMethod == "" {
					p.Debug(print.DebugLevel, "no profile is configured in env var or profile file")
				} else {
					p.Debug(print.DebugLevel, "the configured profile %q does not exist: folder %q is missing", profileSet, config.GetProfileFolderPath(profileSet))
				}

				p.Debug(print.DebugLevel, "the %q profile will be used", activeProfile)

				p.Warn("configured profile %q does not exist, the %q profile configuration will be used\n", profileSet, activeProfile)
			}

			p.Debug(print.DebugLevel, "active configuration profile: %s", activeProfile)

			configKeys := viper.AllSettings()
			configKeysStr := print.BuildDebugStrFromMap(configKeys)
			p.Debug(print.DebugLevel, "configuration keys: %s", configKeysStr)

			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			p := params.Printer
			if flags.FlagToBoolValue(p, cmd, "version") {
				p.Outputf("lionbackup CLI\n")

				parsedDate, err := time.Parse(time.RFC3339, params.Date)
				if err != nil {
					p.Outputf("Version: %s\n", params.CliVersion)
					return nil
				}

				p.Outputf("Version: %s (%s)\n", params.CliVersion, parsedDate.Format(time.DateOnly))

				return nil
			}

			return cmd.Help()
		},
	}
	cmd.SetOut(params.Printer.StdOut)

	err := configureFlags(cmd)
	cobra.CheckErr(err)

	addSubcommands(cmd, params)

	traverseCommands(cmd, func(c *cobra.Command) {
		// Cobra creates the help flag with "help for <command>" as the description
		// We want to override that message by capitalizing the first letter to match the other flag descriptions
		// See spf13/cobra#480
		c.Flags().BoolP("help", "h", false, fmt.Sprintf("Help for %q", c.CommandPath()))

		c.SetArgs(params.Args)
		c.SetIn(params.Printer.StdIn)
		c.SetOut(params.Printer.StdOut)
		c.SetErr(params.Printer.StdErr)

		c.Flags().SetOutput(params.Printer.StdErr)
	})

	beautifyUsageTemplate(cmd)

	return cmd
}

// worksWithInvalidSettings names the commands whose result does not depend on the
// output format and verbosity, or that repair them: the help, the version, the
// shell completion (a shell starts it by itself), "config" and the logout.
func worksWithInvalidSettings(cmd *cobra.Command) bool {
	path := strings.Fields(cmd.CommandPath())[1:]
	if len(path) == 0 || slices.Equal(path, []string{"auth", "logout"}) {
		return true
	}

	return slices.Contains([]string{"config", "help", "completion", cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd}, path[0])
}

// setFlags lists the names of the flags given on the command line.
func setFlags(cmd *cobra.Command) []string {
	var names []string

	cmd.Flags().Visit(func(f *pflag.Flag) { names = append(names, "--"+f.Name) })

	return names
}

func beautifyUsageTemplate(cmd *cobra.Command) {
	cobra.AddTemplateFunc("WhiteBold", print.WhiteBold)

	usageTemplate := cmd.UsageTemplate()
	usageTemplate = strings.NewReplacer(
		`Usage:`, `{{WhiteBold "USAGE"}}`,
		`Examples:`, `{{WhiteBold "EXAMPLES"}}`,
		`Aliases:`, `{{WhiteBold "ALIASES"}}`,
		`Available Commands:`, `{{WhiteBold "AVAILABLE COMMANDS"}}`,
		`Additional Commands:`, `{{WhiteBold "ADDITIONAL COMMANDS"}}`,
		`Global Flags:`, `{{WhiteBold "GLOBAL FLAGS"}}`,
		`Flags:`, `{{WhiteBold "FLAGS"}}`,
		`Additional help topics:`, `{{WhiteBold "ADDITIONAL HELP TOPICS"}}`,
	).Replace(usageTemplate)
	cmd.SetUsageTemplate(usageTemplate)
}

func configureFlags(cmd *cobra.Command) error {
	cmd.Flags().BoolP("version", "v", false, `Show "lionbackup-cli" version`)

	err := globalflags.Configure(cmd.PersistentFlags())
	if err != nil {
		return fmt.Errorf("configure global flags: %w", err)
	}

	return nil
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(auth.NewCmd(params))
	cmd.AddCommand(configCmd.NewCmd(params))
	cmd.AddCommand(curl.NewCmd(params))
	cmd.AddCommand(installcode.NewCmd(params))
	cmd.AddCommand(organization.NewCmd(params))
	cmd.AddCommand(partner.NewCmd(params))
	cmd.AddCommand(permissiongroup.NewCmd(params))
	cmd.AddCommand(project.NewCmd(params))
	cmd.AddCommand(token.NewCmd(params))
	cmd.AddCommand(zone.NewCmd(params))
}

// traverseCommands calls f for c and all of its children.
func traverseCommands(c *cobra.Command, f func(*cobra.Command)) {
	f(c)

	for _, c := range c.Commands() {
		traverseCommands(c, f)
	}
}

// Execute executes the RootCmd and returns true on success and false on failure.
func Execute(params *types.CmdParams) bool {
	cmd := NewRootCmd(params)

	p := params.Printer

	err := cmd.Execute()
	if err != nil {
		err := beautifyUnknownAndMissingCommandsError(cmd, err, params.Args)
		p.Debug(print.ErrorLevel, "execute command: %v", err)
		p.Error("%s", err.Error())
		return false
	}

	return true
}

// Returns a more user-friendly error if the input error is due to unknown/missing subcommands (issue: https://github.com/spf13/cobra/issues/706)
//
// Otherwise, returns the input error unchanged
func beautifyUnknownAndMissingCommandsError(rootCmd *cobra.Command, cmdErr error, args []string) error { // nolint:gocritic // args is a nice name despite shadowing
	if !strings.HasPrefix(cmdErr.Error(), "unknown flag") {
		return cmdErr
	}

	cmd, unparsedInputs, err := rootCmd.Traverse(args)
	if err != nil {
		return cmdErr
	}

	if len(unparsedInputs) == 0 {
		// This shouldn't happen
		// If we're here, Cobra was able to parse everything, thus it wouldn't raise "unknown flag" errors
		return cmdErr
	}

	// If cmd itself has more subcommands, we assume it has no logic by itself (other than --help)
	// We want the error message to state that either a cmd's subcommand is missing, or that the cmd's subcommand called is wrong
	if cmd.HasSubCommands() {
		if strings.HasPrefix(unparsedInputs[0], "-") {
			return &errors.SubcommandMissingError{
				Cmd: cmd,
			}
		}

		return &errors.InputUnknownError{
			ProvidedInput: unparsedInputs[0],
			Cmd:           cmd,
		}
	}

	// If we're here, cmd doesn't have subcommands command
	// If Cobra raised "unknown flag" errors, then it was while parsing cmd's flags
	// To be more user-friendly, we add a usage tip
	err = cmd.ParseFlags(unparsedInputs)
	if err != nil {
		return errors.AppendUsageTip(err, cmd)
	}

	// This shouldn't happen
	// If we're here, Cobra was able to parse cmd's flags, thus it wouldn't raise "unknown flag" errors
	return &errors.InputUnknownError{
		ProvidedInput: unparsedInputs[0],
		Cmd:           cmd,
	}
}
