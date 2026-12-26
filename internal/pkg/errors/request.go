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
	"forbidden":               "The firewall in front of the API refused the request. Repeating it unchanged does not help.",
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
	"internal_error":          "The API failed unexpectedly. The change may have been made: check the resource before you repeat it.",
	"invalid_request":         "The API does not accept one of the values.",
	"invalid_zone":            "The zone is not available. \"lionbackup-cli zone list\" shows the ones that are.",
	"retention_out_of_range":  "The number of retention days is outside the allowed range.",
	"organization_closed":     "The organization is closed or being closed.",
	"project_closed":          "The project is closed or being closed, so it takes no more changes.",
	"billing_blocked":         "The organization is blocked because of unpaid invoices. It cannot create tokens or installation codes until they are paid.",
	"partner_managed":         "The user is a technician of the organization's partner. Remove them with \"lionbackup-cli organization partner member remove\".",
	"partner_technician":      "A technician of the organization's partner cannot become an owner.",
	"partner_held":            "The partner created the organization and the customer has not taken it over yet. The link can end once the customer has done that in the portal.",
	"held_organization_owner": "The user still owns an organization this partner created. It needs a second owner before the user can leave.",
	"invalid_code":            "The code is unknown, used, revoked or expired.",
	"not_recipient":           "The invitation is for another account. Only the user with the e-mail address the partner named can accept it.",
	"already_linked":          "The organization already has a partner. End that link first: lionbackup-cli organization partner end.",
	"is_partner":              "A partner organization cannot be the customer of a partner.",
	"no_link":                 "The organization has no partner.",
	"not_partner_member":      "No user of the organization's partner has this e-mail address.",
	"invalid_logo":            "The logo must be a readable PNG or JPEG of at most 1 MB and 16 megapixels.",
	"invalid_webhook_url":     "The host of the webhook URL cannot be resolved, or its address is not public.",
	"no_webhook":              "There is no webhook whose secret could be replaced. Set a webhook URL first.",
	"no_alert_targets":        "There is nobody to send the test alert to. Set an e-mail address or a webhook first.",
	"invalid_network":         "The entry is no IP address and no network such as 203.0.113.0/24.",
	"network_host_bits_set":   "The address is not the start of its network: write 203.0.113.0/24, not 203.0.113.7/24.",
	"network_not_public":      "The network is private or reserved. The list needs the public address your connection uses.",
	"network_too_broad":       "The network is too large: at most /16 for IPv4 and /32 for IPv6.",
	"duplicate_network":       "The network is in the list twice.",
	"too_many_networks":       "The list can hold at most 50 networks.",
	"allowlist_empty":         "A list that is enforced needs at least one network, or it would refuse every address.",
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
