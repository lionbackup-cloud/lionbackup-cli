package revoke

import (
	"strings"
	"testing"
	"uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
)

var (
	testOrganizationId = uuid.New().String()
	testInvitationId   = uuid.New().String()
)

func TestParseInput(t *testing.T) {
	tests := []struct {
		description   string
		argValues     []string
		flagValues    map[string]string
		isValid       bool
		expectedModel *inputModel
	}{
		{
			description: "base",
			argValues:   []string{testInvitationId},
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
				OrganizationId:  testOrganizationId,
				InvitationId:    testInvitationId,
			},
		},
		{
			description: "no arguments",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     false,
		},
		{
			description: "invitation id invalid",
			argValues:   []string{"invalid-uuid"},
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     false,
		},
		{
			description: "organization id missing",
			argValues:   []string{testInvitationId},
			flagValues:  map[string]string{},
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description  string
		outputFormat string
		revoked      bool
		want         string
	}{
		{description: "revoked", revoked: true, want: "Revoked"},
		{description: "no longer open", revoked: false, want: "no longer open"},
		{description: "json", outputFormat: print.JSONOutputFormat, revoked: true, want: `"revoked": true`},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()

			model := &inputModel{GlobalFlagModel: &globalflags.GlobalFlagModel{OutputFormat: tt.outputFormat}, InvitationId: testInvitationId}
			if err := outputResult(params.Printer, model, tt.revoked); err != nil {
				t.Fatal(err)
			}

			if !strings.Contains(params.Err.String()+params.Out.String(), tt.want) {
				t.Errorf("output %q does not contain %q", params.Err.String()+params.Out.String(), tt.want)
			}
		})
	}
}
