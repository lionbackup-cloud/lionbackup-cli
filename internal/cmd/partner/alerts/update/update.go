package update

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
	lbUtils "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	organizationIdFlag = partnerutils.OrganizationIdFlag
	emailFlag          = "email"
	clearEmailsFlag    = "clear-emails"
	webhookURLFlag     = "webhook-url"
	rotateSecretFlag   = "rotate-secret" //nolint:gosec // a flag name, no secret

	maxEmails          = 10
	emailMaxLength     = 254
	webhookURLMaxLenth = 500
)

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	// Emails replaces the addresses when set; an empty, non-nil slice clears them.
	Emails []string
	// WebhookURL replaces the webhook when set; an empty text removes it.
	WebhookURL   *string
	RotateSecret bool
}

// result is what the command prints: the targets, and the webhook secret
// when this update made one.
type result struct {
	Alerts        *sdk.PartnerAlerts `json:"alerts"`
	WebhookSecret string             `json:"webhook_secret,omitempty"`
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Updates where the partner's alerts go",
		Long: fmt.Sprintf("%s\n%s\n%s\n%s",
			"Updates the alert mail addresses and the webhook. A target whose flags are left out keeps its value.",
			"--email replaces the whole list of addresses (at most ten); repeat it for several. --clear-emails removes all addresses, an empty --webhook-url removes the webhook.",
			`The webhook must be an "https://" URL on a host with public addresses only. A new webhook URL, or a webhook without a secret, gets a new secret; --rotate-secret replaces the secret of the webhook.`,
			"The secret is shown only once, in this answer: store it right away. Every alert POST carries the header X-Lionbackup-Signature: sha256=<HMAC-SHA256 of the raw body with the secret>.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Send the alerts of the partner organization with ID xxx to two addresses`,
				"$ lionbackup-cli partner alerts update --organization-id xxx --email it@example.com --email oncall@example.com"),
			examples.NewExample(
				`Set a webhook, keeping the addresses`,
				"$ lionbackup-cli partner alerts update --organization-id xxx --webhook-url https://hooks.example.com/lionbackup"),
			examples.NewExample(
				`Replace the webhook secret`,
				"$ lionbackup-cli partner alerts update --organization-id xxx --rotate-secret"),
			examples.NewExample(
				`Remove all addresses and the webhook`,
				`$ lionbackup-cli partner alerts update --organization-id xxx --clear-emails --webhook-url ""`),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			// Configure API client
			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			// The API replaces both targets: read the current ones to keep
			// what the flags leave out.
			current, err := apiClient.GetPartnerAlerts(ctx, model.OrganizationId)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			emails, webhookURL, err := mergeTargets(model, current)
			if err != nil {
				return err
			}

			prompt := fmt.Sprintf("Are you sure you want to update the alert targets of the partner organization with ID %q?", model.OrganizationId)

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			alerts, secret, err := apiClient.UpdatePartnerAlerts(ctx, model.OrganizationId, emails, webhookURL, model.RotateSecret)
			if err != nil {
				return errors.NewRequestFailedError(err)
			}

			return outputResult(params.Printer, model.OutputFormat, &result{Alerts: alerts, WebhookSecret: secret})
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, partnerutils.OrganizationIdUsage)
	cmd.Flags().StringArray(emailFlag, nil, "Mail address for alerts; repeat it for several (at most ten). Replaces the whole list")
	cmd.Flags().Bool(clearEmailsFlag, false, "Remove all alert mail addresses")
	cmd.Flags().String(webhookURLFlag, "", `Webhook for alerts, "https://" only (at most 500 characters). Empty removes the webhook`)
	cmd.Flags().Bool(rotateSecretFlag, false, "Replace the secret of the webhook; the new one is shown once")

	cmd.MarkFlagsMutuallyExclusive(emailFlag, clearEmailsFlag)

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		WebhookURL:      flags.FlagToStringPointer(p, cmd, webhookURLFlag),
		RotateSecret:    flags.FlagToBoolValue(p, cmd, rotateSecretFlag),
	}

	if emails := flags.FlagToStringArrayValue(p, cmd, emailFlag); emails != nil {
		model.Emails = emails
	}

	if flags.FlagToBoolValue(p, cmd, clearEmailsFlag) {
		model.Emails = []string{}
	}

	err := validate(&model)
	if err != nil {
		return nil, err
	}

	if model.Emails == nil && model.WebhookURL == nil && !model.RotateSecret {
		return nil, &errors.EmptyUpdateError{}
	}

	p.DebugInputModel(model)

	return &model, nil
}

func validate(model *inputModel) error {
	if len(model.Emails) > maxEmails {
		return &errors.FlagValidationError{
			Flag:    emailFlag,
			Details: fmt.Sprintf("at most %d addresses", maxEmails),
		}
	}

	for _, e := range model.Emails {
		if !strings.Contains(e, "@") || len(e) > emailMaxLength {
			return &errors.FlagValidationError{
				Flag:    emailFlag,
				Details: fmt.Sprintf("%q is no mail address of at most %d characters", e, emailMaxLength),
			}
		}
	}

	if model.WebhookURL != nil && *model.WebhookURL != "" {
		if !strings.HasPrefix(strings.ToLower(*model.WebhookURL), "https://") {
			return &errors.FlagValidationError{
				Flag:    webhookURLFlag,
				Details: `must be an "https://" URL`,
			}
		}

		if len(*model.WebhookURL) > webhookURLMaxLenth {
			return &errors.FlagValidationError{
				Flag:    webhookURLFlag,
				Details: fmt.Sprintf("must have at most %d characters", webhookURLMaxLenth),
			}
		}
	}

	return nil
}

// mergeTargets returns the targets to send: those the flags set, the current
// ones for the rest.
func mergeTargets(model *inputModel, current *sdk.PartnerAlerts) (emails []string, webhookURL *string, err error) {
	if current == nil {
		current = &sdk.PartnerAlerts{}
	}

	emails = current.Emails
	if model.Emails != nil {
		emails = model.Emails
	}

	if emails == nil {
		emails = []string{}
	}

	webhookURL = current.WebhookURL
	if model.WebhookURL != nil {
		webhookURL = nil
		if *model.WebhookURL != "" {
			webhookURL = model.WebhookURL
		}
	}

	if model.RotateSecret && webhookURL == nil {
		return nil, nil, &errors.FlagValidationError{
			Flag:    rotateSecretFlag,
			Details: "there is no webhook whose secret could be replaced",
		}
	}

	return emails, webhookURL, nil
}

func outputResult(p *print.Printer, outputFormat string, res *result) error {
	if res == nil || res.Alerts == nil {
		return fmt.Errorf("response is empty")
	}

	return p.OutputResult(outputFormat, res, func() error {
		p.Info("Updated the alert targets: %d mail address(es), webhook %s\n", len(res.Alerts.Emails), lbUtils.PtrString(res.Alerts.WebhookURL, "none"))

		if res.WebhookSecret != "" {
			p.Outputf("Webhook secret: %s\n", res.WebhookSecret)
			p.Warn("The webhook secret is shown only now: store it right away. Every alert POST carries X-Lionbackup-Signature: sha256=<HMAC-SHA256 of the raw body with this secret>.\n")
		}

		return nil
	})
}
