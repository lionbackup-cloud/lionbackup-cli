package client

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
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

	opts, err := baseOptions(p, cliVersion)
	if err != nil {
		return nil, err
	}

	opts = append(opts, sdk.WithZoneReadyTimeout(60*time.Second))

	switch {
	case creds.AccessToken != "":
		opts = append(opts, sdk.WithAccessToken(creds.AccessToken))
	case creds.Stored:
		opts = append(opts, sdk.WithAPIKey(creds.APIKey), sdk.WithTokenCache(auth.TokenCache(p, TokenEndpoint(), creds.APIKey)))
	default:
		opts = append(opts, sdk.WithAPIKey(creds.APIKey))
	}

	return sdk.New(opts...), nil
}

// ConfigureClientWithKey returns an API client for an API key that is not
// stored yet (auth activate-service-account).
func ConfigureClientWithKey(p *print.Printer, cliVersion, apiKey string) (*sdk.Client, error) {
	opts, err := baseOptions(p, cliVersion)
	if err != nil {
		return nil, err
	}

	return sdk.New(append(opts, sdk.WithAPIKey(apiKey))...), nil
}

func baseOptions(p *print.Printer, cliVersion string) ([]sdk.Option, error) {
	// The token endpoint receives the API key and the API the access token, so
	// both are checked before every use: a profile file or an environment
	// variable does not pass through "config set".
	for _, key := range []string{config.APICustomEndpointKey, config.TokenCustomEndpointKey} {
		err := checkCustomEndpoint(key)
		if err != nil {
			return nil, err
		}
	}

	transport := print.RequestResponseCapturer(p)(http.DefaultTransport)

	return []sdk.Option{
		sdk.WithAPIBase(APIEndpoint()),
		sdk.WithTokenURL(TokenEndpoint()),
		sdk.WithUserAgent(utils.UserAgent(cliVersion)),
		sdk.WithRetryNotice(func(status int, wait time.Duration) {
			p.Info("The API answered %d (%s), trying again in %s\n", status, http.StatusText(status), wait)
		}),
		sdk.WithHTTPClient(&http.Client{Timeout: 5 * time.Minute, Transport: transport}),
	}, nil
}

func checkCustomEndpoint(key string) error {
	endpoint := viper.GetString(key)
	if endpoint == "" {
		return nil
	}

	err := utils.ValidateURLDomain(endpoint)
	if err != nil {
		return fmt.Errorf("%s %q is refused: %w.\n\nTo use the default again, unset LIONBACKUP_%s or run:\n  $ lionbackup-cli config unset --%s",
			key, endpoint, err, strings.ToUpper(key), strings.ReplaceAll(key, "_", "-"))
	}

	return nil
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
