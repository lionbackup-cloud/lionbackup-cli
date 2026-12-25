package list

import (
	"encoding/json"
	"fmt"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"

	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/goccy/go-yaml"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/tables"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lists the current CLI configuration values",
		Long: fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s\n%s",
			"Lists the current CLI configuration values, based on the following sources (in order of precedence):",
			"- Environment variable",
			`  The environment variable is the name of the setting, with underscores ("_") instead of dashes ("-") and the "LIONBACKUP_" prefix.`,
			"  Example: you can set the project ID by setting the environment variable LIONBACKUP_PROJECT_ID.",
			"- Configuration set in CLI",
			`  These are set using the "lionbackup-cli config set" command`,
			`  Example: you can set the project ID by running "lionbackup-cli config set --project-id xxx"`,
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`List your active configuration`,
				"$ lionbackup-cli config list"),
			examples.NewExample(
				`List your active configuration in a json format`,
				"$ lionbackup-cli config list --output-format json"),
		),
		RunE: func(cmd *cobra.Command, _ []string) error {
			configData := viper.AllSettings()

			model := parseInput(params.Printer, cmd)

			activeProfile, err := config.GetProfile()
			if err != nil {
				return fmt.Errorf("get profile: %w", err)
			}

			return outputResult(params.Printer, model.OutputFormat, configData, activeProfile)
		},
	}

	return cmd
}

func parseInput(p *print.Printer, cmd *cobra.Command) *inputModel {
	globalFlags := globalflags.Parse(p, cmd)

	return &inputModel{
		GlobalFlagModel: globalFlags,
	}
}

func outputResult(p *print.Printer, outputFormat string, configData map[string]any, activeProfile string) error {
	switch outputFormat {
	case print.JSONOutputFormat:
		if activeProfile != "" {
			configData["profile"] = activeProfile
		}

		details, err := json.MarshalIndent(configData, "", "  ")
		if err != nil {
			return fmt.Errorf("marshal config list: %w", err)
		}

		p.Outputln(string(details))

		return nil
	case print.YAMLOutputFormat:
		details, err := yaml.MarshalWithOptions(configData, yaml.IndentSequence(true), yaml.UseJSONMarshaler())
		if err != nil {
			return fmt.Errorf("marshal config list: %w", err)
		}

		p.Outputln(string(details))

		return nil
	default:
		// Sort the config options by key
		configKeys := make([]string, 0, len(configData))
		for k := range configData {
			configKeys = append(configKeys, k)
		}

		sort.Strings(configKeys)

		table := tables.NewTable()
		if activeProfile != "" {
			table.SetTitle(fmt.Sprintf("Profile: %q", activeProfile))
		}

		table.SetHeader("NAME", "VALUE")

		for _, key := range configKeys {
			value := configData[key]

			// Convert value to string
			// (Assuming value is either string or bool)
			valueString, ok := value.(string)
			if !ok {
				valueBool, ok := value.(bool)
				if !ok {
					continue
				}

				valueString = strconv.FormatBool(valueBool)
			}

			// Don't show unset values
			if valueString == "" {
				continue
			}

			// Don't show unsupported (deprecated or user-inputted) configuration options
			// that might be present in the config file
			if !slices.Contains(config.ConfigKeys, key) {
				continue
			}

			// Replace "_" with "-" to match the flags
			key = strings.ReplaceAll(key, "_", "-")

			table.AddRow(key, valueString)
			table.AddSeparator()
		}

		err := table.Display(p)
		if err != nil {
			return fmt.Errorf("render table: %w", err)
		}

		return nil
	}
}
