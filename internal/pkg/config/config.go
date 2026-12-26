package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/fileutils"
)

// Supported config keys
const (
	AsyncKey        = "async"
	OutputFormatKey = "output_format"
	ProjectIdKey    = "project_id"
	VerbosityKey    = "verbosity"
	AssumeYesKey    = "assume_yes"

	AllowedUrlDomainKey = "allowed_url_domain"

	// The public API (https://api.lionbackup.cloud/api/v1) and the token
	// endpoint the service-account key is exchanged at. Overriding both turns
	// a profile into one for another environment (dev).
	APICustomEndpointKey   = "api_custom_endpoint"
	TokenCustomEndpointKey = "token_custom_endpoint"

	DefaultProfileName = "default"

	AsyncDefault     = false
	AssumeYesDefault = false

	AllowedUrlDomainDefault = "lionbackup.cloud"

	APIEndpointDefault   = "https://api.lionbackup.cloud/api/v1"
	TokenEndpointDefault = "https://authentik.prod.lionbackup.cloud/application/o/token/" // #nosec G101 -- a URL, no credential
)

const (
	configFolder = "lionbackup-cli"

	configFileName      = "cli-config"
	configFileExtension = "json"

	profileRootFolder    = "profiles"
	profileFileName      = "cli-profile"
	profileFileExtension = "txt"
)

var ConfigKeys = []string{
	AsyncKey,
	OutputFormatKey,
	ProjectIdKey,
	VerbosityKey,
	AssumeYesKey,

	AllowedUrlDomainKey,

	APICustomEndpointKey,
	TokenCustomEndpointKey,
}

var defaultConfigFolderPath string
var configFolderPath string
var profileFilePath string

func InitConfig() {
	dir := defaultConfigFolderPath
	if dir == "" {
		dir = getInitialConfigDir()
	}

	initConfig(dir)
}

func initConfig(configPath string) {
	defaultConfigFolderPath = configPath
	profileFilePath = getInitialProfileFilePath() // Profile file path is in the default config folder

	configProfile, err := GetProfile()
	cobra.CheckErr(err)

	configFolderPath = GetProfileFolderPath(configProfile)

	configFilePath := getConfigFilePath(configFolderPath)

	// This hack is required to allow creating the config file with `viper.WriteConfig`
	// see https://github.com/spf13/viper/issues/851#issuecomment-789393451
	viper.SetConfigFile(configFilePath)
	viper.SetConfigType(configFileExtension)

	f, err := os.Open(configFilePath)
	if !os.IsNotExist(err) {
		if err := viper.ReadConfig(f); err != nil {
			cobra.CheckErr(err)
		}
	}

	defer func() {
		if f != nil {
			if err := f.Close(); err != nil {
				cobra.CheckErr(err)
			}
		}
	}()

	setConfigDefaults()

	viper.AutomaticEnv()
	viper.SetEnvPrefix("lionbackup")
}

// Update writes the given settings into the active profile's config file, removes
// those in unset and leaves the rest of the file as it is. viper.WriteConfig is no
// alternative: it writes every current value, so also what an environment variable
// or a flag set for this one run.
func Update(set map[string]any, unset []string) error {
	path := getConfigFilePath(configFolderPath)

	content, exists, err := fileutils.ReadFileIfExists(path)
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}

	stored := map[string]any{}

	if exists {
		err = json.Unmarshal([]byte(content), &stored)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
	}

	// viper ignores the case of a key, so a key written by hand is the same one.
	settings := make(map[string]any, len(stored)+len(set))
	for key, value := range stored {
		settings[strings.ToLower(key)] = value
	}

	for _, key := range unset {
		delete(settings, key)
	}

	for key, value := range set {
		settings[key] = value
	}

	raw, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	err = os.MkdirAll(configFolderPath, 0o750)
	if err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	return fileutils.WriteFileAtomic(path, append(raw, '\n'), 0o600)
}

// All config keys should be set to a default value so that they can be set as an environment variable
// They will not show in the config list if they are empty
func setConfigDefaults() {
	viper.SetDefault(AsyncKey, AsyncDefault)
	viper.SetDefault(OutputFormatKey, "")
	viper.SetDefault(ProjectIdKey, "")
	viper.SetDefault(AllowedUrlDomainKey, AllowedUrlDomainDefault)
	viper.SetDefault(APICustomEndpointKey, "")
	viper.SetDefault(TokenCustomEndpointKey, "")
}

func getConfigFilePath(configFolder string) string {
	return filepath.Join(configFolder, fmt.Sprintf("%s.%s", configFileName, configFileExtension))
}

func getInitialConfigDir() string {
	configDir, err := os.UserConfigDir()
	cobra.CheckErr(err)

	return filepath.Join(configDir, configFolder)
}

func getInitialProfileFilePath() string {
	configFolderPath := defaultConfigFolderPath
	if configFolderPath == "" {
		configFolderPath = getInitialConfigDir()
	}

	return filepath.Join(configFolderPath, fmt.Sprintf("%s.%s", profileFileName, profileFileExtension))
}

// SetDefaultConfigFolderPath overrides the default config folder path. Intended for testing.
func SetDefaultConfigFolderPath(path string) {
	defaultConfigFolderPath = path
}
