package client

import (
	"strings"
	"testing"

	"github.com/spf13/viper"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
)

// The endpoints receive the API key and the access token, wherever their value
// comes from.
func TestCustomEndpointsAreChecked(t *testing.T) {
	tests := []struct {
		description   string
		key           string
		endpoint      string
		allowedDomain string
		isValid       bool
	}{
		{description: "default endpoints", key: config.TokenCustomEndpointKey, allowedDomain: "lionbackup.cloud", isValid: true},
		{description: "another environment", key: config.TokenCustomEndpointKey, endpoint: "https://authentik.dev.lionbackup.cloud/application/o/token/", allowedDomain: "lionbackup.cloud", isValid: true},
		{description: "token endpoint of another domain", key: config.TokenCustomEndpointKey, endpoint: "https://token.example.com/", allowedDomain: "lionbackup.cloud"},
		{description: "token endpoint without TLS", key: config.TokenCustomEndpointKey, endpoint: "http://authentik.dev.lionbackup.cloud/", allowedDomain: "lionbackup.cloud"},
		{description: "API of another domain", key: config.APICustomEndpointKey, endpoint: "https://api.example.com/api/v1", allowedDomain: "lionbackup.cloud"},
		{description: "domain in the user part", key: config.APICustomEndpointKey, endpoint: "https://api.lionbackup.cloud@example.com/", allowedDomain: "lionbackup.cloud"},
		{description: "any domain allowed", key: config.APICustomEndpointKey, endpoint: "https://api.example.com/api/v1", isValid: true},
		{description: "any domain allowed, still no plain http", key: config.APICustomEndpointKey, endpoint: "http://api.example.com/api/v1"},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			viper.Reset()
			t.Cleanup(viper.Reset)
			t.Setenv("LIONBACKUP_API_KEY", "key")
			viper.Set(config.AllowedUrlDomainKey, tt.allowedDomain)
			viper.Set(tt.key, tt.endpoint)

			params := testparams.NewTestParams()
			_, errStored := ConfigureClient(params.Printer, "test")
			_, errWithKey := ConfigureClientWithKey(params.Printer, "test", "key")

			for _, err := range []error{errStored, errWithKey} {
				if (err == nil) != tt.isValid {
					t.Errorf("got error %v, isValid %v", err, tt.isValid)
				}

				if err != nil && !strings.Contains(err.Error(), "config unset --"+strings.ReplaceAll(tt.key, "_", "-")) {
					t.Errorf("the error does not say how to get rid of the endpoint: %v", err)
				}
			}
		})
	}
}
