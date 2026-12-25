package list

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

var testOrganizationId = uuid.NewString()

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
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
				OrganizationId:  testOrganizationId,
			},
		},
		{
			description: "no values",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "organization id invalid",
			flagValues:  map[string]string{organizationIdFlag: "invalid-uuid"},
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}

func TestDetails(t *testing.T) {
	tests := []struct {
		description string
		doc         sdk.PartnerDocument
		expected    string
	}{
		{"plain", sdk.PartnerDocument{Kind: "partner_contract"}, ""},
		{"variant", sdk.PartnerDocument{Kind: "avv_chain", Variant: utils.Ptr("partner")}, "variant partner"},
		{"periods", sdk.PartnerDocument{Kind: "backup_evidence", Periods: []int64{30, 90, 365}}, "--days 30|90|365"},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			if got := details(&tt.doc); got != tt.expected {
				t.Errorf("details() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	customerId := uuid.NewString()

	tests := []struct {
		description  string
		outputFormat string
		docs         *sdk.PartnerDocuments
		wantErr      bool
		wantOutput   string
		wantWarning  bool
	}{
		{
			description: "nil response",
			wantErr:     true,
		},
		{
			description: "empty",
			docs:        &sdk.PartnerDocuments{Available: true},
			wantOutput:  "No documents found",
		},
		{
			description: "partner and customer documents",
			docs: &sdk.PartnerDocuments{
				Available: true,
				Documents: []sdk.PartnerDocument{{Kind: "partner_contract", TemplateVersion: "1.0", Draft: true}},
				Customers: []sdk.PartnerDocumentCustomer{{
					CustomerOrgID: customerId, CustomerName: "Praxis Muster", CreatedVia: "invitation",
					Documents: []sdk.PartnerDocument{{Kind: "backup_evidence", TemplateVersion: "1.1", Periods: []int64{30, 90}}},
				}},
			},
			wantOutput: customerId,
		},
		{
			description: "not available",
			docs: &sdk.PartnerDocuments{
				Documents: []sdk.PartnerDocument{{Kind: "partner_contract"}},
			},
			wantOutput:  "partner_contract",
			wantWarning: true,
		},
		{
			description:  "json",
			outputFormat: print.JSONOutputFormat,
			docs:         &sdk.PartnerDocuments{Available: true},
			wantOutput:   `"available": true`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()

			err := outputResult(params.Printer, tt.outputFormat, tt.docs)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !strings.Contains(params.Out.String(), tt.wantOutput) {
				t.Errorf("output %q does not contain %q", params.Out.String(), tt.wantOutput)
			}

			if got := strings.Contains(params.Err.String(), "cannot be built"); got != tt.wantWarning {
				t.Errorf("warning = %v, want %v", got, tt.wantWarning)
			}
		})
	}
}
