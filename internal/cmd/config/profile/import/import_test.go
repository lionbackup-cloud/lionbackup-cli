package importProfile

import (
	_ "embed"
	"strconv"
	"testing"

	"github.com/spf13/viper"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

const testProfile = "test-profile"
const testConfig = "@./template/profile.json"
const testNoSet = false

//go:embed template/profile.json
var testConfigContent string

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		nameFlag:   testProfile,
		configFlag: testConfig,
		noSetFlag:  strconv.FormatBool(testNoSet),
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{
			Verbosity: globalflags.VerbosityDefault,
		},
		ProfileName: testProfile,
		Config:      testConfigContent,
		NoSet:       testNoSet,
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
			description: "no flags",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "invalid path",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[configFlag] = "@./template/invalid-file"
			}),
			isValid: false,
		},
	}

	viper.Set(config.AllowedUrlDomainKey, config.AllowedUrlDomainDefault)
	t.Cleanup(viper.Reset)

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}

func TestCheckEndpoints(t *testing.T) {
	tests := []struct {
		description string
		content     string
		allowed     *string
		isValid     bool
	}{
		{description: "default domain while every domain is allowed", content: `{"allowed_url_domain": "lionbackup.cloud", "api_custom_endpoint": "https://api.dev.lionbackup.cloud/api/v1"}`, allowed: utils.Ptr(""), isValid: true},
		{description: "default domain while another one is allowed", content: `{"allowed_url_domain": "lionbackup.cloud", "api_custom_endpoint": "https://api.dev.lionbackup.cloud/api/v1"}`, allowed: utils.Ptr("example.com"), isValid: true},
		{description: "subdomain of the allowed one", content: `{"allowed_url_domain": "dev.lionbackup.cloud"}`, isValid: true},
		{description: "http stays refused while every domain is allowed", content: `{"token_custom_endpoint": "http://token.example.com/"}`, allowed: utils.Ptr("")},
		{description: "empty profile", content: `{}`, isValid: true},
		{description: "another environment", content: `{"api_custom_endpoint": "https://api.dev.lionbackup.cloud/api/v1"}`, isValid: true},
		{description: "null", content: `{"api_custom_endpoint": null}`, isValid: true},
		{description: "foreign token endpoint", content: `{"token_custom_endpoint": "https://token.example.com/"}`},
		{description: "foreign API endpoint", content: `{"api_custom_endpoint": "https://api.example.com/"}`},
		{description: "no TLS", content: `{"token_custom_endpoint": "http://authentik.lionbackup.cloud/"}`},
		{description: "key in capitals", content: `{"Token_Custom_Endpoint": "https://token.example.com/"}`},
		{description: "file allows its own domain", content: `{"allowed_url_domain": "example.com", "token_custom_endpoint": "https://token.example.com/"}`},
		{description: "file allows every domain", content: `{"allowed_url_domain": ""}`},
		{description: "no JSON", content: `{`},
	}

	t.Cleanup(viper.Reset)

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			viper.Set(config.AllowedUrlDomainKey, config.AllowedUrlDomainDefault)

			if tt.allowed != nil {
				viper.Set(config.AllowedUrlDomainKey, *tt.allowed)
			}

			err := checkEndpoints(tt.content)
			if (err == nil) != tt.isValid {
				t.Errorf("checkEndpoints() error = %v, isValid %v", err, tt.isValid)
			}
		})
	}
}
