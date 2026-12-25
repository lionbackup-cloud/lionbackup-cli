package set

import (
	"testing"

	"github.com/google/uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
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
			description:   "no flags",
			flagValues:    map[string]string{},
			isValid:       true,
			expectedModel: &inputModel{},
		},
		{
			description: "project ID set",
			flagValues: map[string]string{
				globalflags.ProjectIdFlag: uuid.NewString(),
			},
			isValid: true,
			expectedModel: &inputModel{
				ProjectIdSet: true,
			},
		},
		{
			description: "custom endpoints of the allowed domain",
			flagValues: map[string]string{ //nolint:gosec // endpoint URLs, no credentials
				allowedUrlDomainFlag:    "lionbackup.cloud",
				apiCustomEndpointFlag:   "https://api.dev.lionbackup.cloud/api/v1",
				tokenCustomEndpointFlag: "https://authentik.dev.lionbackup.cloud/application/o/token/",
			},
			isValid:       true,
			expectedModel: &inputModel{},
		},
		{
			description: "token endpoint outside the allowed domain",
			flagValues: map[string]string{ //nolint:gosec // endpoint URLs, no credentials
				allowedUrlDomainFlag:    "lionbackup.cloud",
				tokenCustomEndpointFlag: "https://token.example.com/",
			},
			isValid: false,
		},
		{
			description: "API endpoint without https",
			flagValues: map[string]string{
				apiCustomEndpointFlag: "http://api.lionbackup.cloud/api/v1",
			},
			isValid: false,
		},
		{
			description: "empty allowed domain accepts any https endpoint",
			flagValues: map[string]string{
				allowedUrlDomainFlag:  "",
				apiCustomEndpointFlag: "https://api.example.com/api/v1",
			},
			isValid:       true,
			expectedModel: &inputModel{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}
