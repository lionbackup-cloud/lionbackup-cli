package importProfile

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

const (
	nameFlag   = "name"
	configFlag = "config"
	noSetFlag  = "no-set"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	ProfileName string
	Config      string
	NoSet       bool
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "import",
		Short: "Imports a CLI configuration profile",
		Long: fmt.Sprintf("%s\n%s",
			"Imports a CLI configuration profile.",
			"Custom endpoints in it must belong to the default domain or to the allowed URL domain of the active profile, because they receive your credentials.",
		),
		Example: examples.Build(
			examples.NewExample(
				`Import a config with name "PROFILE_NAME" from file "./config.json"`,
				"$ lionbackup-cli config profile import --name PROFILE_NAME --config `@./config.json`",
			),
			examples.NewExample(
				`Import a config with name "PROFILE_NAME" from file "./config.json" and do not set as active`,
				"$ lionbackup-cli config profile import --name PROFILE_NAME --config `@./config.json` --no-set",
			),
		),
		Args: args.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			err = config.ImportProfile(params.Printer, model.ProfileName, model.Config, !model.NoSet)
			if err != nil {
				return err
			}

			params.Printer.Info("Successfully imported profile %q\n", model.ProfileName)

			return nil
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().String(nameFlag, "", "Profile name")
	cmd.Flags().VarP(flags.ReadFromFileFlag(), configFlag, "c", "File where configuration will be imported from")
	cmd.Flags().Bool(noSetFlag, false, "Set the imported profile not as active")

	cobra.CheckErr(cmd.MarkFlagRequired(nameFlag))
	cobra.CheckErr(cmd.MarkFlagRequired(configFlag))
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	model := &inputModel{
		GlobalFlagModel: globalFlags,
		ProfileName:     flags.FlagToStringValue(p, cmd, nameFlag),
		Config:          flags.FlagToStringValue(p, cmd, configFlag),
		NoSet:           flags.FlagToBoolValue(p, cmd, noSetFlag),
	}

	if model.Config == "" {
		return nil, &errors.FlagValidationError{
			Flag:    configFlag,
			Details: "must not be empty",
		}
	}

	if model.ProfileName == "" {
		return nil, &errors.FlagValidationError{
			Flag:    nameFlag,
			Details: "must not be empty",
		}
	}

	err := checkEndpoints(model.Config)
	if err != nil {
		return nil, &errors.FlagValidationError{
			Flag:    configFlag,
			Details: err.Error(),
		}
	}

	p.DebugInputModel(model)

	return model, nil
}

// checkEndpoints refuses a profile that would send the credentials to a host that
// neither the current configuration nor the default one allows. The file cannot
// widen that itself through its own allowed_url_domain.
func checkEndpoints(content string) error {
	settings := map[string]any{}

	err := json.Unmarshal([]byte(content), &settings)
	if err != nil {
		return fmt.Errorf("parse the configuration: %w", err)
	}

	allowed := viper.GetString(config.AllowedUrlDomainKey)

	for key, value := range settings {
		// viper ignores the case of a key.
		key = strings.ToLower(key)

		if value == nil {
			continue
		}

		text := fmt.Sprint(value)

		switch key {
		case config.AllowedUrlDomainKey:
			if allowed == "" || text != "" && (utils.IsDomainOf(text, allowed) || utils.IsDomainOf(text, config.AllowedUrlDomainDefault)) {
				continue
			}

			return fmt.Errorf("it sets %s to %q, but this CLI allows %q. If you trust the file, allow its domain first: lionbackup-cli config set --allowed-url-domain %q",
				key, text, allowed, text)
		case config.APICustomEndpointKey, config.TokenCustomEndpointKey:
			if text == "" || utils.ValidateURLOfDomain(text, config.AllowedUrlDomainDefault) == nil {
				continue
			}

			err := utils.ValidateURLOfDomain(text, allowed)
			if err != nil {
				return fmt.Errorf("%s %q is refused: %w", key, text, err)
			}
		}
	}

	return nil
}
