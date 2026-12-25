package sdk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// ── IP allowlists (API 1.7.0-alpha) ──

// AllowlistNetwork is one entry; the API answers the network canonically
// (203.0.113.7/32, 2001:db8::/32) and the description trimmed or null.
type AllowlistNetwork struct {
	Network     string  `json:"network"`
	Description *string `json:"description"`
}

// Allowlist is the backup allowlist of a project or the API allowlist of an
// organization. ZoneReady exists for the backup allowlist only: true once the
// project's storage zone has applied this revision, false while it has not,
// nil when the zone never confirmed anything.
type Allowlist struct {
	Enforced  bool               `json:"enforced"`
	Networks  []AllowlistNetwork `json:"networks"`
	Revision  int64              `json:"revision"`
	ZoneReady *bool              `json:"zone_ready"`
	UpdatedAt *string            `json:"updated_at"`
}

// AllowlistInput is the PUT body: always the whole list. Networks is never
// nil, the API wants an array even when it is empty.
type AllowlistInput struct {
	Enforced bool               `json:"enforced"`
	Networks []AllowlistNetwork `json:"networks"`
}

func backupAllowlistPath(projectID string) string {
	return "/projects/" + url.PathEscape(projectID) + "/backup-allowlist"
}

func apiAllowlistPath(orgID string) string {
	return "/organizations/" + url.PathEscape(orgID) + "/api-allowlist"
}

func (c *Client) GetBackupAllowlist(ctx context.Context, projectID string) (*Allowlist, error) {
	return c.getAllowlist(ctx, backupAllowlistPath(projectID), "backup_allowlist")
}

// PutBackupAllowlist replaces the project's backup allowlist. With ifMatch the
// API refuses (412 revision_mismatch) when the list has another revision.
func (c *Client) PutBackupAllowlist(ctx context.Context, projectID string, in AllowlistInput, ifMatch *int64) (*Allowlist, error) {
	return c.putAllowlist(ctx, backupAllowlistPath(projectID), "backup_allowlist", in, ifMatch)
}

func (c *Client) GetAPIAllowlist(ctx context.Context, orgID string) (*Allowlist, error) {
	return c.getAllowlist(ctx, apiAllowlistPath(orgID), "api_allowlist")
}

func (c *Client) PutAPIAllowlist(ctx context.Context, orgID string, in AllowlistInput, ifMatch *int64) (*Allowlist, error) {
	return c.putAllowlist(ctx, apiAllowlistPath(orgID), "api_allowlist", in, ifMatch)
}

func (c *Client) getAllowlist(ctx context.Context, path, key string) (*Allowlist, error) {
	var out map[string]json.RawMessage
	if err := c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}

	return allowlistFrom(out, key)
}

func (c *Client) putAllowlist(ctx context.Context, path, key string, in AllowlistInput, ifMatch *int64) (*Allowlist, error) {
	if in.Networks == nil {
		in.Networks = []AllowlistNetwork{}
	}

	var headers map[string]string
	if ifMatch != nil {
		headers = map[string]string{"If-Match": `"` + strconv.FormatInt(*ifMatch, 10) + `"`}
	}

	var out map[string]json.RawMessage
	if err := c.doWithHeaders(ctx, http.MethodPut, path, headers, in, &out); err != nil {
		return nil, err
	}

	return allowlistFrom(out, key)
}

// allowlistFrom takes the list out of its envelope; a 200 without it (a
// proxy's page, an explicit null) is an error, not an empty list.
func allowlistFrom(out map[string]json.RawMessage, key string) (*Allowlist, error) {
	var a *Allowlist
	if raw, ok := out[key]; ok {
		if err := json.Unmarshal(raw, &a); err != nil {
			return nil, fmt.Errorf("decode %s: %w", key, err)
		}
	}

	if a == nil {
		return nil, fmt.Errorf("the API answered without the %s", key)
	}

	return a, nil
}

// WaitBackupAllowlistZoneReady polls the project's backup allowlist, starting
// from the answer of the write, until zone_ready is true or null (the zone
// never confirmed anything, nothing to wait for). Like WaitZoneReady the
// timeout counts the pauses; it returns the last answer.
func (c *Client) WaitBackupAllowlistZoneReady(ctx context.Context, projectID string, current *Allowlist, timeout time.Duration) (*Allowlist, error) {
	var waited time.Duration
	for i := 0; ; i++ {
		if current.ZoneReady == nil || *current.ZoneReady {
			return current, nil
		}

		if waited >= timeout {
			return current, fmt.Errorf("%w: the storage zone has not applied revision %d of the backup allowlist after %s",
				ErrZoneSyncTimeout, current.Revision, waited)
		}

		pause := zoneReadyPauses[min(i, len(zoneReadyPauses)-1)]
		if err := c.wait(ctx, pause); err != nil {
			return current, err
		}

		waited += pause

		next, err := c.GetBackupAllowlist(ctx, projectID)
		if err != nil {
			return current, err
		}

		current = next
	}
}
