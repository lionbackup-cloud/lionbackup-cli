package cmd

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
	"github.com/zalando/go-keyring"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

// useOwnFolder gives a test a configuration folder of its own, without
// credentials in the environment or a keyring.
func useOwnFolder(t *testing.T) {
	t.Helper()
	t.Setenv("LIONBACKUP_ACCESS_TOKEN", "")
	t.Setenv("LIONBACKUP_API_KEY", "")
	t.Setenv(config.ProfileEnvVar, "")

	before := config.GetProfileFolderPath(config.DefaultProfileName)

	config.SetDefaultConfigFolderPath(t.TempDir())
	keyring.MockInit()

	t.Cleanup(func() {
		config.SetDefaultConfigFolderPath(before)
		viper.Reset()
	})
}

// run starts the CLI like a new process: only files and the environment are left
// of the run before.
func run(t *testing.T, stdin string, args ...string) (params *testparams.TestParams, ok bool) {
	t.Helper()
	viper.Reset()
	config.InitConfig()

	params = testparams.NewTestParams()
	params.Args = args
	params.Fs = utils.OsFS{}
	params.In.WriteString(stdin)

	return params, Execute(params.CmdParams)
}

func execute(t *testing.T, args ...string) (params *testparams.TestParams, ok bool) {
	t.Helper()
	useOwnFolder(t)

	return run(t, "", args...)
}

func TestDebugOutputHidesWhatTheUserPassed(t *testing.T) {
	const orgID = "3f0c3a52-6d0f-4c0e-9a55-0f9f1c2d3e4f"

	tests := []struct {
		description string
		args        []string
		secrets     []string
		shown       []string
	}{
		{
			description: "invitation code",
			args:        []string{"organization", "partner", "accept", "--organization-id", orgID, "--code", "S3CR-ETC0-DE00-0001"},
			secrets:     []string{"S3CR-ETC0-DE00-0001"},
			shown:       []string{"organization partner accept", "--code", orgID},
		},
		{
			description: "webhook URL",
			args:        []string{"partner", "alerts", "update", "--organization-id", orgID, "--webhook-url", "https://hooks.example.com/s3cr3t-path"},
			secrets:     []string{"s3cr3t-path"},
			shown:       []string{"partner alerts update", "--webhook-url"},
		},
		{
			description: "curl headers and data",
			args:        []string{"curl", "https://api.lionbackup.cloud/api/v1/zones", "-X", "POST", "-H", "Authorization: Bearer s3cr3t-token", "--data", `{"code":"s3cr3t-data"}`},
			secrets:     []string{"s3cr3t-token", "s3cr3t-data"},
			shown:       []string{"Authorization: <hidden>", "https://api.lionbackup.cloud/api/v1/zones"},
		},
		{
			description: "curl header without a colon",
			args:        []string{"curl", "https://api.lionbackup.cloud/api/v1/zones", "-H", "X-Api-Key s3cr3t"},
			secrets:     []string{"s3cr3t"},
			shown:       []string{"Headers: [<hidden>]"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params, _ := execute(t, append(tt.args, "--verbosity", "debug", "--assume-yes")...)
			got := params.Err.String()

			for _, secret := range tt.secrets {
				if strings.Contains(got, secret) {
					t.Errorf("the debug output shows %q:\n%s", secret, got)
				}
			}

			for _, text := range append(tt.shown, "parsed input values") {
				if !strings.Contains(got, text) {
					t.Errorf("the debug output lacks %q:\n%s", text, got)
				}
			}
		})
	}
}
