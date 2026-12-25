package download

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

var (
	testOrganizationId = uuid.NewString()
	testCustomerId     = uuid.NewString()
)

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		organizationIdFlag:         testOrganizationId,
		customerOrganizationIdFlag: testCustomerId,
		daysFlag:                   "365",
		outputFlag:                 "evidence.pdf",
		forceFlag:                  "true",
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel:        &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
		OrganizationId:         testOrganizationId,
		Kind:                   kindBackupEvidence,
		CustomerOrganizationId: testCustomerId,
		Days:                   365,
		Output:                 "evidence.pdf",
		Force:                  true,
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
		isValid       bool
		expectedModel *inputModel
	}{
		{
			description:   "backup evidence",
			argValues:     []string{kindBackupEvidence},
			flagValues:    fixtureFlagValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "partner contract",
			argValues:   []string{kindPartnerContract},
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
				OrganizationId:  testOrganizationId,
				Kind:            kindPartnerContract,
			},
		},
		{
			description: "avv chain",
			argValues:   []string{"avv_chain"},
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId, customerOrganizationIdFlag: testCustomerId},
			isValid:     true,
			expectedModel: &inputModel{
				GlobalFlagModel:        &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
				OrganizationId:         testOrganizationId,
				Kind:                   "avv_chain",
				CustomerOrganizationId: testCustomerId,
			},
		},
		{
			description: "unknown kind",
			argValues:   []string{"invoice"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "no kind",
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "customer document without customer",
			argValues:   []string{"confidentiality"},
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     false,
		},
		{
			description: "partner document with customer",
			argValues:   []string{kindAvvPartner},
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId, customerOrganizationIdFlag: testCustomerId},
			isValid:     false,
		},
		{
			description: "days for another kind",
			argValues:   []string{"evidence_pack"},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[daysFlag] = "90"
			}),
			isValid: false,
		},
		{
			description: "days invalid",
			argValues:   []string{kindBackupEvidence},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[daysFlag] = "60"
			}),
			isValid: false,
		},
		{
			description: "days zero",
			argValues:   []string{kindBackupEvidence},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[daysFlag] = "0"
			}),
			isValid: false,
		},
		{
			description: "customer id invalid",
			argValues:   []string{kindBackupEvidence},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[customerOrganizationIdFlag] = "invalid-uuid"
			}),
			isValid: false,
		},
		{
			description: "organization id missing",
			argValues:   []string{kindPartnerContract},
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

func TestWriteResult(t *testing.T) {
	tests := []struct {
		description string
		output      string
		doc         *sdk.Download
		existing    bool
		force       bool
		wantErr     bool
		wantFile    string
	}{
		{
			description: "nil response",
			wantErr:     true,
		},
		{
			description: "explicit output",
			output:      "mine.pdf",
			doc:         &sdk.Download{Body: []byte("%PDF"), Filename: "server.pdf"},
			wantFile:    "mine.pdf",
		},
		{
			description: "suggested name",
			doc:         &sdk.Download{Body: []byte("%PDF"), Filename: "lionbackup-partnervertrag-2026-12-22.pdf"},
			wantFile:    "lionbackup-partnervertrag-2026-12-22.pdf",
		},
		{
			description: "suggested name with a path is reduced to the fallback",
			doc:         &sdk.Download{Body: []byte("%PDF"), Filename: "../evil.pdf"},
			wantFile:    "lionbackup-partner_contract.pdf",
		},
		{
			description: "no suggested name",
			doc:         &sdk.Download{Body: []byte("%PDF")},
			wantFile:    "lionbackup-partner_contract.pdf",
		},
		{
			description: "existing file",
			output:      "mine.pdf",
			doc:         &sdk.Download{Body: []byte("%PDF")},
			existing:    true,
			wantErr:     true,
		},
		{
			description: "existing file with force",
			output:      "mine.pdf",
			doc:         &sdk.Download{Body: []byte("%PDF")},
			existing:    true,
			force:       true,
			wantFile:    "mine.pdf",
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			dir := t.TempDir()
			t.Chdir(dir)

			if tt.existing {
				if err := os.WriteFile(filepath.Join(dir, tt.output), []byte("old"), 0o600); err != nil {
					t.Fatalf("prepare: %v", err)
				}
			}

			model := &inputModel{Kind: kindPartnerContract, Output: tt.output, Force: tt.force}
			params := testparams.NewTestParams()

			err := writeResult(params.Printer, model, tt.doc)
			if (err != nil) != tt.wantErr {
				t.Fatalf("writeResult() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantFile == "" {
				return
			}

			got, err := os.ReadFile(filepath.Join(dir, tt.wantFile))
			if err != nil {
				t.Fatalf("read %s: %v", tt.wantFile, err)
			}

			if string(got) != "%PDF" {
				t.Fatalf("content = %q", got)
			}
		})
	}
}
