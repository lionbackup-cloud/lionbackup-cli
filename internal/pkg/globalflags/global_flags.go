package globalflags

import (
	"fmt"
	"slices"
	"strings"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

const (
	AsyncFlag     = "async"
	AssumeYesFlag = "assume-yes"
	ProjectIdFlag = "project-id"

	DebugVerbosity   = string(print.DebugLevel)
	InfoVerbosity    = string(print.InfoLevel)
	WarningVerbosity = string(print.WarningLevel)
	ErrorVerbosity   = string(print.ErrorLevel)

	VerbosityDefault = InfoVerbosity
)

var (
	outputFormats = []string{print.JSONOutputFormat, print.PrettyOutputFormat, print.NoneOutputFormat, print.YAMLOutputFormat}
	verbosities   = []string{DebugVerbosity, InfoVerbosity, WarningVerbosity, ErrorVerbosity}

	OutputFormatFlag = flags.StringEnumFlag(
		"output-format",
		outputFormats,
		"Output format,",
		flags.StringEnumIgnoreCase[string](),
		flags.StringEnumShortHand[string]("o"),
	)
	VerbosityFlag = flags.StringEnumFlag(
		"verbosity",
		verbosities,
		"Verbosity of the CLI,",
		flags.StringEnumDefaultValue(VerbosityDefault),
		flags.StringEnumIgnoreCase[string](),
	)
)

type GlobalFlagModel struct {
	Async        bool
	AssumeYes    bool
	OutputFormat string
	ProjectId    string
	Verbosity    string
}

func Configure(flagSet *pflag.FlagSet) error {
	flagSet.VarP(flags.UUIDFlag(), ProjectIdFlag, "p", "Project ID")

	err := viper.BindPFlag(config.ProjectIdKey, flagSet.Lookup(ProjectIdFlag))
	if err != nil {
		return fmt.Errorf("bind --%s flag to config: %w", ProjectIdFlag, err)
	}

	OutputFormatFlag.Register(flagSet)

	err = viper.BindPFlag(config.OutputFormatKey, flagSet.Lookup(OutputFormatFlag.Name()))
	if err != nil {
		return fmt.Errorf("bind --%s flag to config: %w", OutputFormatFlag.Name(), err)
	}

	flagSet.Bool(AsyncFlag, false, "If set, runs the command asynchronously")

	err = viper.BindPFlag(config.AsyncKey, flagSet.Lookup(AsyncFlag))
	if err != nil {
		return fmt.Errorf("bind --%s flag to config: %w", AsyncFlag, err)
	}

	flagSet.BoolP(AssumeYesFlag, "y", false, "If set, skips all confirmation prompts")

	err = viper.BindPFlag(config.AssumeYesKey, flagSet.Lookup(AssumeYesFlag))
	if err != nil {
		return fmt.Errorf("bind --%s flag to config: %w", AssumeYesFlag, err)
	}

	VerbosityFlag.Register(flagSet)

	err = viper.BindPFlag(config.VerbosityKey, flagSet.Lookup(VerbosityFlag.Name()))
	if err != nil {
		return fmt.Errorf("bind --%s flag to config: %w", VerbosityFlag.Name(), err)
	}

	return nil
}

// Validate checks the settings with a fixed set of values that can also come from
// an environment variable or a config file, where no flag checks them.
func Validate() error {
	for _, setting := range []struct {
		key    string
		values []string
	}{
		{config.OutputFormatKey, outputFormats},
		{config.VerbosityKey, verbosities},
	} {
		value := viper.GetString(setting.key)
		if value != "" && !slices.Contains(setting.values, strings.ToLower(value)) {
			return fmt.Errorf("the value %q of %s is invalid, possible values are: %s.\n\nIt comes from the environment variable LIONBACKUP_%s or from the configuration; to remove it there, run:\n  $ lionbackup-cli config unset --%s",
				value, setting.key, strings.Join(setting.values, ", "), strings.ToUpper(setting.key), strings.ReplaceAll(setting.key, "_", "-"))
		}
	}

	return nil
}

func Parse(_ *print.Printer, _ *cobra.Command) *GlobalFlagModel {
	return &GlobalFlagModel{
		Async:        viper.GetBool(config.AsyncKey),
		AssumeYes:    viper.GetBool(config.AssumeYesKey),
		OutputFormat: strings.ToLower(viper.GetString(config.OutputFormatKey)),
		ProjectId:    viper.GetString(config.ProjectIdKey),
		Verbosity:    strings.ToLower(viper.GetString(config.VerbosityKey)),
	}
}
