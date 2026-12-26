package errors

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

const (
	MISSING_PROJECT_ID = `the project ID is not currently set.
	
It can be set on the command level by re-running your command with the --project-id flag.
	
You can configure it for all commands by running:
	
  $ lionbackup-cli config set --project-id xxx
	
or you can also set it through the environment variable [LIONBACKUP_PROJECT_ID]`

	EMPTY_UPDATE = `please specify at least one field to update.
	
Get details on the available flags by re-running your command with the --help flag.`

	REQUIRED_MUTUALLY_EXCLUSIVE_FLAGS = `the following flags are mutually exclusive and at least one of them is required: %s`

	FAILED_AUTH = `you are not authenticated.

Activate a service account key from the portal (Developer) by running:
  $ lionbackup-cli auth activate-service-account --api-key -

or set the environment variable [LIONBACKUP_API_KEY] to the key.`

	KEYRING_UNAVAILABLE = `no stored credentials were found, and the system keyring cannot be read: %v

If your service account key is stored there, unlock the keyring and try again.
Otherwise activate a service account key from the portal (Developer) by running:
  $ lionbackup-cli auth activate-service-account --api-key -

or set the environment variable [LIONBACKUP_API_KEY] to the key.`

	KEYRING_CLEANUP = `the system keyring cannot be reached: %v

If the service account key was stored there, it still is. Unlock the keyring and log out again, or revoke the key in the portal (Developer).`

	FAILED_SERVICE_ACCOUNT_ACTIVATION = `could not setup authentication based on the provided service account credentials. 
Please double check if they are correctly configured.

For more details run:
  $ lionbackup-cli auth activate-service-account -h`

	SET_INEXISTENT_PROFILE = `the configuration profile %[1]q you are trying to set doesn't exist.

To create it, run:
  $ lionbackup-cli config profile create %[1]q`

	DELETE_INEXISTENT_PROFILE = `the configuration profile %q does not exist.

To list all profiles, run:
  $ lionbackup-cli config profile list`

	DELETE_DEFAULT_PROFILE = `the default configuration profile %q cannot be deleted.`

	FLAG_VALIDATION = `the provided flag --%s is invalid: %s`

	ARG_VALIDATION = `the provided argument "%s" is invalid: %s`

	ARG_UNKNOWN = `unknown argument %q`

	ARG_MISSING = `missing argument %q`

	SINGLE_ARG_EXPECTED = `expected 1 argument %q, %d were provided`

	SINGLE_OPTIONAL_ARG_EXPECTED = `expected no more than 1 argument %q, %d were provided`

	SUBCOMMAND_UNKNOWN = `unknown subcommand %q`

	SUBCOMMAND_MISSING = `missing subcommand`

	INVALID_PROFILE_NAME = `the profile name %q is invalid.
	
The profile name can only contain lowercase letters, numbers, and "-" and cannot be empty or "default". It can't start with a "-".`

	USAGE_TIP = `For usage help, run:
  $ %s --help`

	PROFILE_ALREADY_EXISTS = `profile %[1]q already exists. 

To delete it, run:
  $ lionbackup-cli config profile delete %[1]s`

	PROFILE_DOES_NOT_EXIST = `The profile %q does not exist.

To list all profiles, run:
  $ lionbackup-cli config profile list`

	FILE_ALREADY_EXISTS = `file %q already exists in the export path. Delete the existing file or define a different export path`

	FLAG_MUST_BE_PROVIDED_WHEN_ANOTHER_FLAG_IS_SET = `The flag %[1]q must be provided when %[2]q is set`

	MULTIPLE_FLAGS_MUST_BE_PROVIDED_WHEN_ANOTHER_FLAG_IS_SET = `The flags %[1]v must be provided when one of the flags %[2]v is set`

	ONE_OF_THE_FLAGS_MUST_BE_PROVIDED_WHEN_ANOTHER_FLAG_IS_SET = `One of the flags %[1]v must be provided when %[2]q is set`
)

type ProjectIdError struct{}

func (e *ProjectIdError) Error() string {
	return MISSING_PROJECT_ID
}

type EmptyUpdateError struct{}

func (e *EmptyUpdateError) Error() string {
	return EMPTY_UPDATE
}

type AuthError struct{}

func (e *AuthError) Error() string {
	return FAILED_AUTH
}

// KeyringUnavailableError: whether credentials are stored cannot be told, e.g.
// because the keyring is locked.
type KeyringUnavailableError struct {
	Err error
}

func (e *KeyringUnavailableError) Error() string {
	return fmt.Sprintf(KEYRING_UNAVAILABLE, e.Err)
}

func (e *KeyringUnavailableError) Unwrap() error { return e.Err }

// KeyringCleanupError: the credentials in the fallback file are gone, those in
// the keyring could not be removed.
type KeyringCleanupError struct {
	Err error
	// RemovedFromFile: the key was in the fallback file, so the keyring holds at
	// most an older one.
	RemovedFromFile bool
}

func (e *KeyringCleanupError) Error() string {
	return fmt.Sprintf(KEYRING_CLEANUP, e.Err)
}

func (e *KeyringCleanupError) Unwrap() error { return e.Err }

type ActivateServiceAccountError struct{}

func (e *ActivateServiceAccountError) Error() string {
	return FAILED_SERVICE_ACCOUNT_ACTIVATION
}

type SetInexistentProfile struct {
	Profile string
}

func (e *SetInexistentProfile) Error() string {
	return fmt.Sprintf(SET_INEXISTENT_PROFILE, e.Profile)
}

type DeleteInexistentProfile struct {
	Profile string
}

func (e *DeleteInexistentProfile) Error() string {
	return fmt.Sprintf(DELETE_INEXISTENT_PROFILE, e.Profile)
}

type DeleteDefaultProfile struct {
	DefaultProfile string
}

func (e *DeleteDefaultProfile) Error() string {
	return fmt.Sprintf(DELETE_DEFAULT_PROFILE, e.DefaultProfile)
}

type FlagValidationError struct {
	Flag    string
	Details string
}

func (e *FlagValidationError) Error() string {
	return fmt.Sprintf(FLAG_VALIDATION, e.Flag, e.Details)
}

type RequiredMutuallyExclusiveFlagsError struct {
	Flags []string
}

func (e *RequiredMutuallyExclusiveFlagsError) Error() string {
	return fmt.Sprintf(REQUIRED_MUTUALLY_EXCLUSIVE_FLAGS, strings.Join(e.Flags, ", "))
}

type ArgValidationError struct {
	Arg     string
	Details string
}

func (e *ArgValidationError) Error() string {
	return fmt.Sprintf(ARG_VALIDATION, e.Arg, e.Details)
}

type SingleArgExpectedError struct {
	Cmd      *cobra.Command
	Expected string
	Count    int
}

func (e *SingleArgExpectedError) Error() string {
	var err error
	if e.Count > 1 {
		err = fmt.Errorf(SINGLE_ARG_EXPECTED, e.Expected, e.Count)
	} else {
		err = fmt.Errorf(ARG_MISSING, e.Expected)
	}

	return AppendUsageTip(err, e.Cmd).Error()
}

type SingleOptionalArgExpectedError struct {
	Cmd      *cobra.Command
	Expected string
	Count    int
}

func (e *SingleOptionalArgExpectedError) Error() string {
	err := fmt.Errorf(SINGLE_OPTIONAL_ARG_EXPECTED, e.Expected, e.Count)
	return AppendUsageTip(err, e.Cmd).Error()
}

// Used when an unexpected non-flag input (either arg or subcommand) is found
type InputUnknownError struct {
	ProvidedInput string
	Cmd           *cobra.Command
}

func (e *InputUnknownError) Error() string {
	// To decide whether the unexpected input is an arg or a subcommand, we assume that only leaf commands (ie, don't have subcomamnds) take args
	var err error
	if !e.Cmd.HasSubCommands() {
		err = fmt.Errorf(ARG_UNKNOWN, e.ProvidedInput)
	} else {
		err = fmt.Errorf(SUBCOMMAND_UNKNOWN, e.ProvidedInput)
	}

	return AppendUsageTip(err, e.Cmd).Error()
}

type SubcommandMissingError struct {
	Cmd *cobra.Command
}

func (e *SubcommandMissingError) Error() string {
	err := fmt.Errorf("%s", SUBCOMMAND_MISSING)
	return AppendUsageTip(err, e.Cmd).Error()
}

// Returns a wrapped error whose message adds a tip on how to check out --help for the command
func AppendUsageTip(err error, cmd *cobra.Command) error {
	tip := fmt.Sprintf(USAGE_TIP, cmd.CommandPath())
	return fmt.Errorf("%w.\n\n%s", err, tip)
}

type InvalidProfileNameError struct {
	Profile string
}

func (e *InvalidProfileNameError) Error() string {
	return fmt.Sprintf(INVALID_PROFILE_NAME, e.Profile)
}

type ProfileAlreadyExistsError struct {
	Profile string
}

func (e *ProfileAlreadyExistsError) Error() string {
	return fmt.Sprintf(PROFILE_ALREADY_EXISTS, e.Profile)
}

type ProfileDoesNotExistError struct {
	Profile string
}

func (e *ProfileDoesNotExistError) Error() string {
	return fmt.Sprintf(PROFILE_DOES_NOT_EXIST, e.Profile)
}

type FileAlreadyExistsError struct {
	Filename string
}

func (e *FileAlreadyExistsError) Error() string { return fmt.Sprintf(FILE_ALREADY_EXISTS, e.Filename) }

type DependingFlagIsMissing struct {
	MissingFlag string
	SetFlag     string
}

func (e *DependingFlagIsMissing) Error() string {
	return fmt.Sprintf(FLAG_MUST_BE_PROVIDED_WHEN_ANOTHER_FLAG_IS_SET, fmt.Sprintf("--%s", e.MissingFlag), fmt.Sprintf("--%s", e.SetFlag))
}

type MultipleFlagsAreMissing struct {
	MissingFlags []string
	SetFlags     []string
}

func (e *MultipleFlagsAreMissing) Error() string {
	return fmt.Sprintf(MULTIPLE_FLAGS_MUST_BE_PROVIDED_WHEN_ANOTHER_FLAG_IS_SET, e.MissingFlags, e.SetFlags)
}

type OneOfFlagsIsMissing struct {
	MissingFlags []string
	SetFlag      string
}

func (e *OneOfFlagsIsMissing) Error() string {
	return fmt.Sprintf(ONE_OF_THE_FLAGS_MUST_BE_PROVIDED_WHEN_ANOTHER_FLAG_IS_SET, e.MissingFlags, e.SetFlag)
}

// ___FORMATTING_ERRORS_________________________________________________________

// InvalidFormatError indicates that an unsupported format was provided.
type InvalidFormatError struct {
	Format string // The invalid format that was provided
}

func (e *InvalidFormatError) Error() string {
	if e.Format != "" {
		return fmt.Sprintf("unsupported format provided: %s", e.Format)
	}
	return "unsupported format provided"
}

// NewInvalidFormatError creates a new InvalidFormatError with the provided format.
func NewInvalidFormatError(format string) *InvalidFormatError {
	return &InvalidFormatError{
		Format: format,
	}
}

// ___BUILD_REQUEST_ERRORS______________________________________________________
// BuildRequestError indicates that a request could not be built.
type BuildRequestError struct {
	Reason string // Optional: specific reason why the request failed to build
	Err    error  // Optional: underlying error
}

func (e *BuildRequestError) Error() string {
	if e.Reason != "" && e.Err != nil {
		return fmt.Sprintf("could not build request (%s): %v", e.Reason, e.Err)
	}

	if e.Reason != "" {
		return fmt.Sprintf("could not build request: %s", e.Reason)
	}

	if e.Err != nil {
		return fmt.Sprintf("could not build request: %v", e.Err)
	}

	return "could not build request"
}

func (e *BuildRequestError) Unwrap() error {
	return e.Err
}

// NewBuildRequestError creates a new BuildRequestError with optional reason and underlying error.
func NewBuildRequestError(reason string, err error) *BuildRequestError {
	return &BuildRequestError{
		Reason: reason,
		Err:    err,
	}
}
