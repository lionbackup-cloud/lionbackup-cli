package set

import (
	"bytes"
	"os"
	"path/filepath"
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

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		organizationIdFlag: testOrganizationId,
		fileFlag:           "./logo.png",
		confirmRightsFlag:  "true",
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
		OrganizationId:  testOrganizationId,
		File:            "./logo.png",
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
			description:   "base",
			flagValues:    fixtureFlagValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "no values",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "rights not confirmed",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, confirmRightsFlag)
			}),
			isValid: false,
		},
		{
			description: "rights explicitly not confirmed",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[confirmRightsFlag] = "false"
			}),
			isValid: false,
		},
		{
			description: "file missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, fileFlag)
			}),
			isValid: false,
		},
		{
			description: "file empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[fileFlag] = ""
			}),
			isValid: false,
		},
		{
			description: "organization id invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[organizationIdFlag] = "invalid-uuid"
			}),
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}

func TestReadLogo(t *testing.T) {
	png := append(append([]byte{}, pngMagic...), []byte("rest")...)
	jpeg := append(append([]byte{}, jpegMagic...), 0xE0, 0x00)

	tests := []struct {
		description string
		content     []byte
		missing     bool
		wantErr     bool
	}{
		{description: "png", content: png},
		{description: "jpeg", content: jpeg},
		{description: "svg", content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), wantErr: true},
		{description: "gif", content: []byte("GIF89a...."), wantErr: true},
		{description: "empty", content: []byte{}, wantErr: true},
		{description: "too large", content: append(append([]byte{}, pngMagic...), make([]byte, maxLogoBytes)...), wantErr: true},
		{description: "exactly the limit", content: append(append([]byte{}, pngMagic...), make([]byte, maxLogoBytes-len(pngMagic))...)},
		{description: "missing file", missing: true, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "logo")
			if !tt.missing {
				if err := os.WriteFile(path, tt.content, 0o600); err != nil {
					t.Fatalf("prepare: %v", err)
				}
			}

			got, err := readLogo(path)
			if (err != nil) != tt.wantErr {
				t.Fatalf("readLogo() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && !bytes.Equal(got, tt.content) {
				t.Fatal("content changed")
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description  string
		outputFormat string
		resp         *sdk.PartnerProfile
		wantErr      bool
	}{
		{
			description: "nil response",
			wantErr:     true,
		},
		{
			description: "without hash",
			resp:        &sdk.PartnerProfile{DisplayName: "Muster IT"},
		},
		{
			description: "base",
			resp:        &sdk.PartnerProfile{DisplayName: "Muster IT", LogoSHA256: utils.Ptr("ab")},
		},
		{
			description:  "json",
			outputFormat: print.JSONOutputFormat,
			resp:         &sdk.PartnerProfile{DisplayName: "Muster IT"},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.outputFormat, tt.resp)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
