package client

import (
	"errors"
	"net/http"
	"time"

	"github.com/spf13/viper"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/auth"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	cliErr "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

// ConfigureClient returns an API client for the current profile: its endpoints
// (api_custom_endpoint, token_custom_endpoint), its credentials and a transport
// that prints requests at debug verbosity.
func ConfigureClient(p *print.Printer, cliVersion string) (*sdk.Client, error) {
	creds, err := auth.GetCredentials(p)
	if errors.Is(err, auth.ErrNotAuthenticated) {
		return nil, &cliErr.AuthError{}
	}

	if err != nil {
		return nil, err
	}

	opts := append(baseOptions(p, cliVersion), sdk.WithZoneReadyTimeout(60*time.Second))

	switch {
	case creds.AccessToken != "":
		opts = append(opts, sdk.WithAccessToken(creds.AccessToken))
	case creds.Stored:
		opts = append(opts, sdk.WithAPIKey(creds.APIKey), sdk.WithTokenCache(auth.TokenCache(p)))
	default:
		opts = append(opts, sdk.WithAPIKey(creds.APIKey))
	}

	return sdk.New(opts...), nil
}

// ConfigureClientWithKey returns an API client for an API key that is not
// stored yet (auth activate-service-account).
func ConfigureClientWithKey(p *print.Printer, cliVersion, apiKey string) *sdk.Client {
	return sdk.New(append(baseOptions(p, cliVersion), sdk.WithAPIKey(apiKey))...)
}

func baseOptions(p *print.Printer, cliVersion string) []sdk.Option {
	transport := print.RequestResponseCapturer(p)(http.DefaultTransport)

	return []sdk.Option{
		sdk.WithAPIBase(APIEndpoint()),
		sdk.WithTokenURL(TokenEndpoint()),
		sdk.WithUserAgent(utils.UserAgent(cliVersion)),
		sdk.WithHTTPClient(&http.Client{Timeout: 5 * time.Minute, Transport: transport}),
	}
}

// APIEndpoint is the API base URL of the current profile.
func APIEndpoint() string {
	if u := viper.GetString(config.APICustomEndpointKey); u != "" {
		return u
	}

	return config.APIEndpointDefault
}

// TokenEndpoint is the token endpoint of the current profile.
func TokenEndpoint() string {
	if u := viper.GetString(config.TokenCustomEndpointKey); u != "" {
		return u
	}

	return config.TokenEndpointDefault
}
