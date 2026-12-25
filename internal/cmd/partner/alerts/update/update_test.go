package update

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const testWebhook = "https://hooks.example.com/lionbackup"

var testOrganizationId = uuid.NewString()

func baseModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
		OrganizationId:  testOrganizationId,
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		description   string
		argValues     []string
		flagValues    map[string]string
		repeatFlags   map[string][]string
		isValid       bool
		expectedModel *inputModel
	}{
		{
			description: "emails and webhook",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId, webhookURLFlag: testWebhook},
			repeatFlags: map[string][]string{emailFlag: {"a@example.com", "b@example.com"}},
			isValid:     true,
			expectedModel: baseModel(func(model *inputModel) {
				model.Emails = []string{"a@example.com", "b@example.com"}
				model.WebhookURL = utils.Ptr(testWebhook)
			}),
		},
		{
			description: "clear emails",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId, clearEmailsFlag: "true"},
			isValid:     true,
			expectedModel: baseModel(func(model *inputModel) {
				model.Emails = []string{}
			}),
		},
		{
			description: "remove webhook",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId, webhookURLFlag: ""},
			isValid:     true,
			expectedModel: baseModel(func(model *inputModel) {
				model.WebhookURL = utils.Ptr("")
			}),
		},
		{
			description: "rotate only",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId, rotateSecretFlag: "true"},
			isValid:     true,
			expectedModel: baseModel(func(model *inputModel) {
				model.RotateSecret = true
			}),
		},
		{
			description: "nothing to update",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     false,
		},
		{
			description: "organization id missing",
			flagValues:  map[string]string{webhookURLFlag: testWebhook},
			isValid:     false,
		},
		{
			description: "email and clear emails",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId, clearEmailsFlag: "true"},
			repeatFlags: map[string][]string{emailFlag: {"a@example.com"}},
			isValid:     false,
		},
		{
			description: "invalid email",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			repeatFlags: map[string][]string{emailFlag: {"no-address"}},
			isValid:     false,
		},
		{
			description: "too many emails",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			repeatFlags: map[string][]string{emailFlag: strings.Split("1@x,2@x,3@x,4@x,5@x,6@x,7@x,8@x,9@x,10@x,11@x", ",")},
			isValid:     false,
		},
		{
			description: "http webhook",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId, webhookURLFlag: "http://hooks.example.com"},
			isValid:     false,
		},
		{
			description: "webhook too long",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId, webhookURLFlag: "https://" + strings.Repeat("a", 500)},
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInputWithAdditionalFlags(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.repeatFlags, tt.isValid)
		})
	}
}

func TestMergeTargets(t *testing.T) {
	current := &sdk.PartnerAlerts{
		Emails:           []string{"old@example.com"},
		WebhookURL:       utils.Ptr("https://old.example.com"),
		WebhookSecretSet: true,
	}

	tests := []struct {
		description     string
		model           *inputModel
		current         *sdk.PartnerAlerts
		expectedEmails  []string
		expectedWebhook *string
		wantErr         bool
	}{
		{
			description:     "only emails keeps the webhook",
			model:           baseModel(func(m *inputModel) { m.Emails = []string{"new@example.com"} }),
			current:         current,
			expectedEmails:  []string{"new@example.com"},
			expectedWebhook: utils.Ptr("https://old.example.com"),
		},
		{
			description:     "only webhook keeps the emails",
			model:           baseModel(func(m *inputModel) { m.WebhookURL = utils.Ptr(testWebhook) }),
			current:         current,
			expectedEmails:  []string{"old@example.com"},
			expectedWebhook: utils.Ptr(testWebhook),
		},
		{
			description:     "clear emails and remove webhook",
			model:           baseModel(func(m *inputModel) { m.Emails = []string{}; m.WebhookURL = utils.Ptr("") }),
			current:         current,
			expectedEmails:  []string{},
			expectedWebhook: nil,
		},
		{
			description:     "rotate keeps both",
			model:           baseModel(func(m *inputModel) { m.RotateSecret = true }),
			current:         current,
			expectedEmails:  []string{"old@example.com"},
			expectedWebhook: utils.Ptr("https://old.example.com"),
		},
		{
			description: "rotate without webhook",
			model:       baseModel(func(m *inputModel) { m.RotateSecret = true }),
			current:     &sdk.PartnerAlerts{Emails: []string{"old@example.com"}},
			wantErr:     true,
		},
		{
			description: "rotate while removing the webhook",
			model:       baseModel(func(m *inputModel) { m.RotateSecret = true; m.WebhookURL = utils.Ptr("") }),
			current:     current,
			wantErr:     true,
		},
		{
			description:     "nil current sends an empty list",
			model:           baseModel(func(m *inputModel) { m.WebhookURL = utils.Ptr(testWebhook) }),
			expectedEmails:  []string{},
			expectedWebhook: utils.Ptr(testWebhook),
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			emails, webhook, err := mergeTargets(tt.model, tt.current)
			if (err != nil) != tt.wantErr {
				t.Fatalf("mergeTargets() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			if diff := cmp.Diff(emails, tt.expectedEmails); diff != "" {
				t.Errorf("emails do not match: %s", diff)
			}

			if diff := cmp.Diff(webhook, tt.expectedWebhook); diff != "" {
				t.Errorf("webhook does not match: %s", diff)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	alerts := &sdk.PartnerAlerts{Emails: []string{"a@example.com"}, WebhookURL: utils.Ptr(testWebhook), WebhookSecretSet: true}

	tests := []struct {
		description  string
		outputFormat string
		res          *result
		wantErr      bool
		wantSecret   bool
	}{
		{
			description: "nil response",
			wantErr:     true,
		},
		{
			description: "nil alerts",
			res:         &result{},
			wantErr:     true,
		},
		{
			description: "without new secret",
			res:         &result{Alerts: alerts},
		},
		{
			description: "with new secret",
			res:         &result{Alerts: alerts, WebhookSecret: "whsec_test"},
			wantSecret:  true,
		},
		{
			description:  "json with new secret",
			outputFormat: print.JSONOutputFormat,
			res:          &result{Alerts: alerts, WebhookSecret: "whsec_test"},
			wantSecret:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()

			err := outputResult(params.Printer, tt.outputFormat, tt.res)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got := strings.Contains(params.Out.String(), "whsec_test"); got != tt.wantSecret {
				t.Errorf("secret in output = %v, want %v (output %q)", got, tt.wantSecret, params.Out.String())
			}
		})
	}
}
