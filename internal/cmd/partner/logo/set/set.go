package set

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/partnerutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/client"
	lbUtils "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	organizationIdFlag = partnerutils.OrganizationIdFlag
	fileFlag           = "file"
	confirmRightsFlag  = "confirm-rights"

	// maxLogoBytes keeps the JSON body (the image in Base64, a third larger)
	// under the API's 1 MB body limit.
	maxLogoBytes = 750 << 10
)

var (
	pngMagic  = []byte("\x89PNG\r\n\x1a\n")
	jpegMagic = []byte{0xFF, 0xD8, 0xFF}
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	File           string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set",
		Short: "Sets the partner logo",
		Long: fmt.Sprintf("%s\n%s\n%s",
			"Uploads the logo the lionbackup Wizard shows next to the partner's name: a PNG or JPEG file of at most 750 KB.",
			"The portal stores it as a new PNG of at most 512 x 512 pixels, without metadata. Packages already handed out keep their old logo.",
			"The upload records that you hold the rights to the logo, so --confirm-rights is required.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Set the logo of the partner organization with ID xxx from the file logo.png`,
				"$ lionbackup-cli partner logo set --organization-id xxx --file ./logo.png --confirm-rights"),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			content, err := readLogo(model.File)
			if err != nil {
				return err
			}

			// Configure API client
			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			prompt := fmt.Sprintf("Are you sure you want to set %q as the logo of the partner organization with ID %q, confirming that you hold the rights to it?", model.File, model.OrganizationId)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			resp, err := apiClient.SetPartnerLogo(ctx, model.OrganizationId, base64.StdEncoding.EncodeToString(content))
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
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, partnerutils.OrganizationIdUsage)
	cmd.Flags().String(fileFlag, "", "Path of the logo, a PNG or JPEG file of at most 750 KB")
	cmd.Flags().Bool(confirmRightsFlag, false, "Confirm that you hold the rights to the logo; required")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag, fileFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	if !flags.FlagToBoolValue(p, cmd, confirmRightsFlag) {
		return nil, &errors.FlagValidationError{
			Flag:    confirmRightsFlag,
			Details: "the upload records that you hold the rights to the logo: confirm it with --confirm-rights",
		}
	}

	file := flags.FlagToStringValue(p, cmd, fileFlag)
	if file == "" {
		return nil, &errors.FlagValidationError{
			Flag:    fileFlag,
			Details: "must not be empty",
		}
	}

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		File:            file,
	}

	p.DebugInputModel(model)

	return &model, nil
}

// readLogo reads a PNG or JPEG file of at most maxLogoBytes.
func readLogo(path string) ([]byte, error) {
	f, err := os.Open(path) //nolint:gosec // the path is the caller's choice
	if err != nil {
		return nil, fmt.Errorf("open logo: %w", err)
	}
	defer f.Close() //nolint:errcheck // read only

	content, err := io.ReadAll(io.LimitReader(f, maxLogoBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read logo: %w", err)
	}

	err = validateLogo(content)
	if err != nil {
		return nil, err
	}

	return content, nil
}

func validateLogo(content []byte) error {
	if len(content) > maxLogoBytes {
		return &errors.FlagValidationError{
			Flag:    fileFlag,
			Details: "the logo must have at most 750 KB; shrink it first",
		}
	}

	if !bytes.HasPrefix(content, pngMagic) && !bytes.HasPrefix(content, jpegMagic) {
		return &errors.FlagValidationError{
			Flag:    fileFlag,
			Details: "the logo must be a PNG or JPEG file",
		}
	}

	return nil
}

func outputResult(p *print.Printer, outputFormat string, resp *sdk.PartnerProfile) error {
	if resp == nil {
		return fmt.Errorf("response is empty")
	}

	return p.OutputResult(outputFormat, resp, func() error {
		p.Outputf("Set the logo of the partner %q. SHA-256 of the stored PNG: %s\n", resp.DisplayName, lbUtils.PtrString(resp.LogoSHA256, "-"))
		return nil
	})
}
