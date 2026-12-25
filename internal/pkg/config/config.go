package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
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

// Write saves the config file (wrapping `viper.WriteConfig`) and ensures that its directory exists
func Write() error {
	err := os.MkdirAll(configFolderPath, 0o750)
	if err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	return viper.WriteConfig()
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
