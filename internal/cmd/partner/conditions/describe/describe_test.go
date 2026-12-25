package describe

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

func TestFormatPercent(t *testing.T) {
	for in, want := range map[float64]string{10: "10 %", 12.5: "12.5 %", 0: "0 %"} {
		if got := formatPercent(in); got != want {
			t.Errorf("formatPercent(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description  string
		outputFormat string
		conditions   *sdk.PartnerConditions
		wantErr      bool
		wantOutput   string
	}{
		{
			description: "nil response",
			wantErr:     true,
		},
		{
			description: "no rate set",
			conditions:  &sdk.PartnerConditions{},
			wantOutput:  "none set",
		},
		{
			description: "with planned rates",
			conditions: &sdk.PartnerConditions{
				DiscountPercent: utils.Ptr(10.0),
				ValidFrom:       utils.Ptr("2026-11-01"),
				PartnerSince:    utils.Ptr("2026-11-01 09:00:00"),
				Planned:         []sdk.DiscountRate{{ValidFrom: "2027-01-01", DiscountPercent: 12.5}},
			},
			wantOutput: "12.5 %",
		},
		{
			description:  "json",
			outputFormat: print.JSONOutputFormat,
			conditions:   &sdk.PartnerConditions{DiscountPercent: utils.Ptr(10.0)},
			wantOutput:   `"discount_percent": 10`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()

			err := outputResult(params.Printer, tt.outputFormat, tt.conditions)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !strings.Contains(params.Out.String(), tt.wantOutput) {
				t.Errorf("output %q does not contain %q", params.Out.String(), tt.wantOutput)
			}
		})
	}
}
