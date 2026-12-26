package download

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/partnerutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/client"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	organizationIdFlag = partnerutils.OrganizationIdFlag
	osFlag             = "os"
	installCodeFlag    = "install-code"
	outputFlag         = "output"
	forceFlag          = "force"

	osWindows = "Windows"
	osLinux   = "Linux"
)

var operatingSystems = []string{osWindows, osLinux}

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	// OperatingSystem is empty with an installation code that names it.
	OperatingSystem string
	// WithInstallCode says whether --install-code was given; the code itself
	// is resolved after parsing and kept out of the model, which is logged.
	WithInstallCode bool
	Output          string
	Force           bool
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "download",
		Short: "Downloads the partner's lionbackup Wizard package",
		Long: fmt.Sprintf("%s\n%s\n%s\n%s",
			"Downloads a ZIP with the published lionbackup Wizard, the partner's signed branding and its logo. The package is built anew on every call, at most five a minute.",
			"With --install-code and the project of the code (--project-id, or the configured project), the package also carries the installation code, which the Wizard fills in and deletes after redeeming it. That needs a write role in the project, and the project's organization must be an active customer of the partner.",
			"--os is required without an installation code; with one it must match the code's. The code is read from a file (@path) or from stdin (-), never from the command line, and is sent in a header so that it stays out of access logs.",
			"Without --output, the file is saved in the current directory under the name the API suggests. An existing file is only overwritten with --force.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Download the Windows package of the partner organization with ID xxx`,
				"$ lionbackup-cli partner wizard-package download --organization-id xxx --os Windows"),
			examples.NewExample(
				`Download a Linux package that installs with the code in code.txt for the project with ID yyy`,
				"$ lionbackup-cli partner wizard-package download --organization-id xxx --os Linux --project-id yyy --install-code @./code.txt --output wizard-linux.zip"),
			examples.NewExample(
				`Type the installation code (hidden input on a terminal)`,
				"$ lionbackup-cli partner wizard-package download --organization-id xxx --project-id yyy --install-code -"),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			installCode, err := resolveInstallCode(params.Printer, cmd)
			if err != nil {
				return err
			}

			err = partnerutils.CheckOverwrite(model.Output, model.Force)
			if err != nil {
				return err
			}

			// Configure API client
			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			// Call API
			pkg, err := apiClient.GetPartnerWizardPackage(ctx, model.OrganizationId, model.OperatingSystem, projectIdOf(model), installCode)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return writeResult(params.Printer, model, pkg)
		},
	}
	configureFlags(cmd, params)

	return cmd
}

func configureFlags(cmd *cobra.Command, params *types.CmdParams) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, partnerutils.OrganizationIdUsage)
	cmd.Flags().String(osFlag, "", fmt.Sprintf("Platform of the lionbackup Wizard: %s. Required without --install-code", strings.Join(operatingSystems, " or ")))

	installCode := flags.SecretFlag(installCodeFlag, params)
	cmd.Flags().Var(installCode, installCodeFlag, installCode.Usage()+" An open installation code of the project (--project-id), as created for it")

	cmd.Flags().String(outputFlag, "", "Path of the ZIP. If unset, the name the API suggests, in the current directory")
	cmd.Flags().Bool(forceFlag, false, "Overwrite an existing file")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		WithInstallCode: cmd.Flags().Changed(installCodeFlag),
		Output:          flags.FlagToStringValue(p, cmd, outputFlag),
		Force:           flags.FlagToBoolValue(p, cmd, forceFlag),
	}

	if osValue := flags.FlagToStringValue(p, cmd, osFlag); osValue != "" {
		normalized, ok := normalizeOS(osValue)
		if !ok {
			return nil, &errors.FlagValidationError{
				Flag:    osFlag,
				Details: fmt.Sprintf("must be %s", strings.Join(operatingSystems, " or ")),
			}
		}

		model.OperatingSystem = normalized
	}

	if model.WithInstallCode {
		if model.ProjectId == "" {
			return nil, &errors.FlagValidationError{
				Flag:    installCodeFlag,
				Details: "needs the project of the code: pass --project-id or configure a project",
			}
		}
	} else {
		if model.OperatingSystem == "" {
			return nil, &errors.FlagValidationError{
				Flag:    osFlag,
				Details: "required without --install-code",
			}
		}

		// A configured project is simply not sent; an explicit one without
		// a code is a mistake the API would refuse.
		if projectFlag := cmd.Flag(globalflags.ProjectIdFlag); projectFlag != nil && projectFlag.Changed {
			return nil, &errors.FlagValidationError{
				Flag:    globalflags.ProjectIdFlag,
				Details: "only used together with --install-code",
			}
		}
	}

	p.DebugInputModel(model)

	return &model, nil
}

func normalizeOS(value string) (string, bool) {
	for _, o := range operatingSystems {
		if strings.EqualFold(value, o) {
			return o, true
		}
	}

	return "", false
}

// resolveInstallCode reads the installation code from its file or stdin;
// empty without --install-code.
func resolveInstallCode(p *print.Printer, cmd *cobra.Command) (string, error) {
	code, err := flags.ResolveSecretFlag(p, cmd, installCodeFlag)
	if err != nil {
		return "", err
	}

	if code == nil {
		return "", nil
	}

	trimmed := strings.TrimSpace(*code)
	if trimmed == "" {
		return "", &errors.FlagValidationError{
			Flag:    installCodeFlag,
			Details: "the installation code is empty",
		}
	}

	return trimmed, nil
}

// projectIdOf returns the project to send: only together with a code.
func projectIdOf(model *inputModel) string {
	if !model.WithInstallCode || model.GlobalFlagModel == nil {
		return ""
	}

	return model.ProjectId
}

func fallbackFilename(operatingSystem string) string {
	if operatingSystem == "" {
		return "lionbackup-wizard.zip"
	}

	return fmt.Sprintf("lionbackup-wizard-%s.zip", strings.ToLower(operatingSystem))
}

func writeResult(p *print.Printer, model *inputModel, pkg *sdk.Download) error {
	if pkg == nil {
		return fmt.Errorf("response is empty")
	}

	path := partnerutils.OutputPath(model.Output, pkg.Filename, fallbackFilename(model.OperatingSystem))

	mode := partnerutils.PublicFileMode
	if model.WithInstallCode {
		mode = partnerutils.SecretFileMode
	}

	err := partnerutils.WriteDownload(path, pkg.Body, model.Force, mode)
	if err != nil {
		return err
	}

	p.Info("Saved the lionbackup Wizard package to %q (%d bytes)\n", path, len(pkg.Body))

	if model.WithInstallCode {
		p.Info("The package carries the installation code; the lionbackup Wizard fills it in and deletes it after redeeming it. Hand the package only to the customer it is meant for.\n")
	}

	return nil
}
