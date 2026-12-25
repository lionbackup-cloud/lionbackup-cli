package unset

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
)

const (
	asyncFlag        = globalflags.AsyncFlag
	outputFormatFlag = "output-format"
	projectIdFlag    = globalflags.ProjectIdFlag
	verbosityFlag    = "verbosity"
	assumeYesFlag    = globalflags.AssumeYesFlag

	allowedUrlDomainFlag    = "allowed-url-domain"
	apiCustomEndpointFlag   = "api-custom-endpoint"
	tokenCustomEndpointFlag = "token-custom-endpoint"
)

type inputModel struct {
	Async        bool
	OutputFormat bool
	ProjectId    bool
	Verbosity    bool
	AssumeYes    bool

	AllowedUrlDomain    bool
	APICustomEndpoint   bool
	TokenCustomEndpoint bool
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "unset",
		Short: "Unsets CLI configuration options",
		Long:  "Unsets CLI configuration options, undoing past usages of the `lionbackup-cli config set` command.",
		Args:  args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Unset the project ID stored in your configuration`,
				"$ lionbackup-cli config unset --project-id"),
			examples.NewExample(
				`Use the production API and token endpoint again`,
				"$ lionbackup-cli config unset --api-custom-endpoint --token-custom-endpoint"),
		),
		RunE: func(cmd *cobra.Command, _ []string) error {
			model := parseInput(params.Printer, cmd)

			if model.Async {
				viper.Set(config.AsyncKey, config.AsyncDefault)
			}

			if model.OutputFormat {
				viper.Set(config.OutputFormatKey, "")
			}

			if model.ProjectId {
				viper.Set(config.ProjectIdKey, "")
			}

			if model.Verbosity {
				viper.Set(config.VerbosityKey, globalflags.VerbosityDefault)
			}

			if model.AssumeYes {
				viper.Set(config.AssumeYesKey, config.AssumeYesDefault)
			}

			if model.AllowedUrlDomain {
				viper.Set(config.AllowedUrlDomainKey, config.AllowedUrlDomainDefault)
			}

			if model.APICustomEndpoint {
				viper.Set(config.APICustomEndpointKey, "")
			}

			if model.TokenCustomEndpoint {
				viper.Set(config.TokenCustomEndpointKey, "")
			}

			err := config.Write()
			if err != nil {
				return fmt.Errorf("write config to file: %w", err)
			}

			return nil
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Bool(asyncFlag, false, "Configuration option to run commands asynchronously")
	cmd.Flags().Bool(projectIdFlag, false, "Project ID")
	cmd.Flags().Bool(outputFormatFlag, false, "Output format")
	cmd.Flags().Bool(verbosityFlag, false, "Verbosity of the CLI")
	cmd.Flags().Bool(assumeYesFlag, false, "If set, skips all confirmation prompts")

	cmd.Flags().Bool(allowedUrlDomainFlag, false, fmt.Sprintf("Domain name, used for the verification of the custom endpoints and of the URLs given to the curl command. If unset, defaults to %s", config.AllowedUrlDomainDefault))
	cmd.Flags().Bool(apiCustomEndpointFlag, false, fmt.Sprintf("lionbackup API base URL. If unset, uses the default base URL %s", config.APIEndpointDefault))
	cmd.Flags().Bool(tokenCustomEndpointFlag, false, fmt.Sprintf("Custom token endpoint. If unset, uses the default token endpoint %s", config.TokenEndpointDefault))
}

func parseInput(p *print.Printer, cmd *cobra.Command) *inputModel {
	model := inputModel{
		Async:        flags.FlagToBoolValue(p, cmd, asyncFlag),
		OutputFormat: flags.FlagToBoolValue(p, cmd, outputFormatFlag),
		ProjectId:    flags.FlagToBoolValue(p, cmd, projectIdFlag),
		Verbosity:    flags.FlagToBoolValue(p, cmd, verbosityFlag),
		AssumeYes:    flags.FlagToBoolValue(p, cmd, assumeYesFlag),

		AllowedUrlDomain:    flags.FlagToBoolValue(p, cmd, allowedUrlDomainFlag),
		APICustomEndpoint:   flags.FlagToBoolValue(p, cmd, apiCustomEndpointFlag),
		TokenCustomEndpoint: flags.FlagToBoolValue(p, cmd, tokenCustomEndpointFlag),
	}

	p.DebugInputModel(model)

	return &model
}
