package errors

import (
	sysErrors "errors"
	"fmt"
	"strings"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

// ___REQUESTS_ERRORS___________________________________________________________
// RequestFailedError indicates that an API request failed.
// If the provided error is an API error, the status code and the API's error code are part of the message,
// with an explanation for the codes a user can act on.
type RequestFailedError struct {
	Err error // Optional: underlying error
}

func (e *RequestFailedError) Error() string {
	msg := "request failed"

	if e.Err == nil {
		return msg
	}

	var apiErr *sdk.APIError
	if !sysErrors.As(e.Err, &apiErr) {
		return msg + fmt.Sprintf(": %v", e.Err)
	}

	msg += fmt.Sprintf(" (%d): %s", apiErr.Status, apiErr.Code)
	if hint := apiErrorHint(apiErr); hint != "" {
		msg += "\n\n" + hint
	}

	return msg
}

func (e *RequestFailedError) Unwrap() error {
	return e.Err
}

// NewRequestFailedError creates a new RequestFailedError with optional details.
func NewRequestFailedError(err error) *RequestFailedError {
	return &RequestFailedError{
		Err: err,
	}
}

// apiErrorHints explains the API's error codes (apps/bz/portal/openapi.yaml)
// a user can do something about.
var apiErrorHints = map[string]string{
	"invalid_token":           "The access token was refused. Activate the service account key again, or check in the portal that it was not revoked.",
	"owner_inactive":          "The user who owns this service account is not active any more.",
	"forbidden":               "This service account may not use the API.",
	"permission_denied":       "Your role does not allow this action on the resource.",
	"not_found":               "The resource does not exist, or your role does not include it.",
	"rate_limited":            "The API's rate limit (60 requests per minute) was still exceeded after waiting. Try again in a minute.",
	"service_unavailable":     "The API is temporarily unavailable. Try again shortly.",
	"revision_mismatch":       "The allowlist was changed in the meantime. Read it again and repeat the change.",
	"last_owner":              "The organization, or the owner group, needs at least one owner.",
	"project_last_owner":      "The project needs at least one owner.",
	"owner_group":             "An owner group cannot be changed or deleted this way.",
	"group_not_empty":         "Remove all members from the permission group first.",
	"not_org_member":          "The user is not a member of the organization. Invite them first.",
	"already_member":          "The user is already a member of the organization.",
	"user_not_registered":     "No user is registered with this e-mail address.",
	"identity_provider_error": "The identity provider did not complete the change. Try again shortly.",
	"backup_ip_not_allowed":   "The project's backup allowlist does not contain the address this request came from.",
	"payload_too_large":       "The request is too large.",
}

func apiErrorHint(e *sdk.APIError) string {
	if e.Code == "api_ip_not_allowed" {
		from := "the address this request came from"
		if e.ClientIP != "" {
			from += " (" + e.ClientIP + ")"
		}

		return "The organization's API allowlist does not contain " + from + ". An owner, admin or network member " +
			"of the organization can add the address in the portal under API allowlist; the portal itself is not " +
			"restricted by this list."
	}

	hint := apiErrorHints[e.Code]
	if e.Index != nil {
		hint = strings.TrimSpace(fmt.Sprintf("%s Refused entry: index %d.", hint, *e.Index))
	}

	return hint
}
