package download

import (
	"context"
	"fmt"
	"slices"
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
	kindArg = "KIND"

	organizationIdFlag         = partnerutils.OrganizationIdFlag
	customerOrganizationIdFlag = "customer-organization-id"
	daysFlag                   = "days"
	outputFlag                 = "output"
	forceFlag                  = "force"

	kindPartnerContract = "partner_contract"
	kindAvvPartner      = "avv_partner"
	kindBackupEvidence  = "backup_evidence"
)

var (
	kinds = []string{kindPartnerContract, kindAvvPartner, "avv_chain", "confidentiality", "evidence_pack", kindBackupEvidence}
	// partnerKinds are about the partner itself, without a customer.
	partnerKinds = []string{kindPartnerContract, kindAvvPartner}
	periods      = []int64{30, 90, 365}
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId         string
	Kind                   string
	CustomerOrganizationId string
	Days                   int64
	Output                 string
	Force                  bool
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("download %s", kindArg),
		Short: "Downloads a partner document as PDF",
		Long: fmt.Sprintf("%s\n%s\n%s\n%s",
			fmt.Sprintf("Downloads a document of the partner program as PDF. %s is one of: %s.", kindArg, strings.Join(kinds, ", ")),
			`partner_contract (the partner agreement) and avv_partner (the data processing agreement between the partner and lionbackup) are the partner's own; every other kind is about a customer and needs --customer-organization-id. See "lionbackup-cli partner document list".`,
			"The PDF is built anew from the current data, and the download is recorded in the audit log of the partner organization and, for a customer document, of the customer's organization.",
			"Without --output, the file is saved in the current directory under the name the API suggests. An existing file is only overwritten with --force.",
		),
		Args: args.SingleArg(kindArg, validateKind),
		Example: examples.Build(
			examples.NewExample(
				`Download the partner agreement of the partner organization with ID xxx`,
				"$ lionbackup-cli partner document download partner_contract --organization-id xxx"),
			examples.NewExample(
				`Download the backup evidence of the last 365 days for the customer organization with ID yyy to evidence.pdf`,
				"$ lionbackup-cli partner document download backup_evidence --organization-id xxx --customer-organization-id yyy --days 365 --output evidence.pdf"),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			// Fail before the download, which the audit log records.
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
			doc, err := apiClient.GetPartnerDocument(ctx, model.OrganizationId, model.Kind, model.CustomerOrganizationId, int(model.Days))
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return writeResult(params.Printer, model, doc)
		},
	}
	configureFlags(cmd)

	return cmd
}

func validateKind(value string) error {
	if !slices.Contains(kinds, value) {
		return fmt.Errorf("must be one of: %s", strings.Join(kinds, ", "))
	}

	return nil
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, partnerutils.OrganizationIdUsage)
	cmd.Flags().Var(flags.UUIDFlag(), customerOrganizationIdFlag, "ID of the customer organization the document is about; required for every kind but partner_contract and avv_partner")
	cmd.Flags().Int64(daysFlag, 0, "Period a backup_evidence covers, in days: 30, 90 or 365. If unset, 90")
	cmd.Flags().String(outputFlag, "", "Path of the PDF. If unset, the name the API suggests, in the current directory")
	cmd.Flags().Bool(forceFlag, false, "Overwrite an existing file")

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel:        globalFlags,
		OrganizationId:         flags.FlagToStringValue(p, cmd, organizationIdFlag),
		Kind:                   inputArgs[0],
		CustomerOrganizationId: flags.FlagToStringValue(p, cmd, customerOrganizationIdFlag),
		Output:                 flags.FlagToStringValue(p, cmd, outputFlag),
		Force:                  flags.FlagToBoolValue(p, cmd, forceFlag),
	}

	if days := flags.FlagToInt64Pointer(p, cmd, daysFlag); days != nil {
		model.Days = *days
	}

	err := validate(&model, cmd.Flags().Changed(daysFlag))
	if err != nil {
		return nil, err
	}

	p.DebugInputModel(model)

	return &model, nil
}

func validate(model *inputModel, daysSet bool) error {
	partnerKind := slices.Contains(partnerKinds, model.Kind)

	if partnerKind && model.CustomerOrganizationId != "" {
		return &errors.FlagValidationError{
			Flag:    customerOrganizationIdFlag,
			Details: fmt.Sprintf("%s is the partner's own document, about no customer", model.Kind),
		}
	}

	if !partnerKind && model.CustomerOrganizationId == "" {
		return &errors.FlagValidationError{
			Flag:    customerOrganizationIdFlag,
			Details: fmt.Sprintf("required for %s, which is about a customer", model.Kind),
		}
	}

	if daysSet {
		if model.Kind != kindBackupEvidence {
			return &errors.FlagValidationError{
				Flag:    daysFlag,
				Details: fmt.Sprintf("only %s covers a period", kindBackupEvidence),
			}
		}

		if !slices.Contains(periods, model.Days) {
			return &errors.FlagValidationError{
				Flag:    daysFlag,
				Details: "must be 30, 90 or 365",
			}
		}
	}

	return nil
}

func writeResult(p *print.Printer, model *inputModel, doc *sdk.Download) error {
	if doc == nil {
		return fmt.Errorf("response is empty")
	}

	path := partnerutils.OutputPath(model.Output, doc.Filename, fmt.Sprintf("lionbackup-%s.pdf", model.Kind))

	err := partnerutils.WriteDownload(path, doc.Body, model.Force, partnerutils.PublicFileMode)
	if err != nil {
		return err
	}

	p.Info("Saved the %s document to %q (%d bytes)\n", model.Kind, path, len(doc.Body))

	return nil
}
