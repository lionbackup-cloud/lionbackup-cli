package export

import (
	"fmt"
	"path/filepath"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"

	"github.com/spf13/cobra"
)

const (
	profileNameArg = "PROFILE_NAME"

	filePathFlag = "file-path"

	configFileExtension = "json"
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	ProfileName string
	FilePath    string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("export %s", profileNameArg),
		Short: "Exports a CLI configuration profile",
		Long:  "Exports a CLI configuration profile.",
		Example: examples.Build(
			examples.NewExample(
				`Export a profile with name "PROFILE_NAME" to a file in your current directory`,
				"$ lionbackup-cli config profile export PROFILE_NAME",
			),
			examples.NewExample(
				`Export a profile with name "PROFILE_NAME"" to a specific file path FILE_PATH`,
				"$ lionbackup-cli config profile export PROFILE_NAME --file-path FILE_PATH",
			),
		),
		Args: args.SingleArg(profileNameArg, nil),
		RunE: func(cmd *cobra.Command, args []string) error {
			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			err = config.ExportProfile(params.Printer, model.ProfileName, model.FilePath)
			if err != nil {
				return fmt.Errorf("could not export profile: %w", err)
			}

			params.Printer.Info("Exported profile %q to %q\n", model.ProfileName, model.FilePath)

			return nil
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().StringP(filePathFlag, "f", "", "If set, writes the config to the given file path. If unset, writes the config to you current directory with the name of the profile. E.g. '--file-path ~/my-config.json'")
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	profileName := inputArgs[0]
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		ProfileName:     profileName,
		FilePath:        flags.FlagToStringValue(p, cmd, filePathFlag),
	}

	// If filePath contains does not contain a file name, then add a default name
	if model.FilePath == "" {
		exportFileName := fmt.Sprintf("%s.%s", model.ProfileName, configFileExtension)
		model.FilePath = filepath.Join(model.FilePath, exportFileName)
	}

	p.DebugInputModel(model)

	return &model, nil
}
