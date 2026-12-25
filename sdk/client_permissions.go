package sdk

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ── Members and permission groups (API 1.5.0-alpha) ──

// Member is an organization member (openapi.yaml Member). ID is the identity
// provider's numeric user id, the one the member and group paths take.
type Member struct {
	ID int64 `json:"id"`
	// Email is lower-case; nil only when the API could not read it back right
	// after a write.
	Email *string `json:"email"`
	Name  *string `json:"name"`
	Role  string  `json:"role"`
}

type PermissionGroupMember struct {
	ID    int64   `json:"id"`
	Email string  `json:"email"`
	Name  *string `json:"name"`
}

// PermissionGroup grants its members the project role Level on the projects
// in ProjectIDs; a group bound to no project grants nothing.
type PermissionGroup struct {
	ID         string                  `json:"id"`
	Name       string                  `json:"name"`
	Level      string                  `json:"level"`
	ProjectIDs []string                `json:"project_ids"`
	Members    []PermissionGroupMember `json:"members"`
}

func membersPath(orgID string) string {
	return "/organizations/" + url.PathEscape(orgID) + "/members"
}

func memberPath(orgID string, userID int64) string {
	return membersPath(orgID) + "/" + strconv.FormatInt(userID, 10)
}

func groupsPath(orgID string) string {
	return "/organizations/" + url.PathEscape(orgID) + "/permission-groups"
}

func groupPath(orgID, groupID string) string {
	return groupsPath(orgID) + "/" + url.PathEscape(groupID)
}

// ListMembers returns the organization's members; readable by its owners and
// admins and by the owners of one of its projects.
func (c *Client) ListMembers(ctx context.Context, orgID string) ([]Member, error) {
	var out struct {
		Members []Member `json:"members"`
	}
	if err := c.do(ctx, http.MethodGet, membersPath(orgID), nil, &out); err != nil {
		return nil, err
	}

	return out.Members, nil
}

// InviteMember adds a registered user to the organization as `member`.
func (c *Client) InviteMember(ctx context.Context, orgID, email string) (*Member, error) {
	var out struct {
		Member *Member `json:"member"`
	}
	if err := c.do(ctx, http.MethodPost, membersPath(orgID), map[string]any{"email": email}, &out); err != nil {
		return nil, err
	}

	return out.Member, nil
}

// UpdateMember changes a member's organization role (organization owners only).
func (c *Client) UpdateMember(ctx context.Context, orgID string, userID int64, role string) (*Member, error) {
	var out struct {
		Member *Member `json:"member"`
	}
	if err := c.do(ctx, http.MethodPatch, memberPath(orgID, userID), map[string]any{"role": role}, &out); err != nil {
		return nil, err
	}

	return out.Member, nil
}

// RemoveMember removes the user from every role and permission group of the
// organization and drops their direct project grants.
func (c *Client) RemoveMember(ctx context.Context, orgID string, userID int64) error {
	return c.do(ctx, http.MethodDelete, memberPath(orgID, userID), nil, nil)
}

// ListPermissionGroups returns the groups the owner manages, with members.
func (c *Client) ListPermissionGroups(ctx context.Context, orgID string) ([]PermissionGroup, error) {
	var out struct {
		Groups []PermissionGroup `json:"permission_groups"`
	}
	if err := c.do(ctx, http.MethodGet, groupsPath(orgID), nil, &out); err != nil {
		return nil, err
	}

	return out.Groups, nil
}

func (c *Client) GetPermissionGroup(ctx context.Context, orgID, groupID string) (*PermissionGroup, error) {
	var out struct {
		Group *PermissionGroup `json:"permission_group"`
	}
	if err := c.do(ctx, http.MethodGet, groupPath(orgID, groupID), nil, &out); err != nil {
		return nil, err
	}

	return out.Group, nil
}

// CreatePermissionGroup creates an empty group; in carries name, level and,
// for a project-bound group, project_id.
func (c *Client) CreatePermissionGroup(ctx context.Context, orgID string, in map[string]any) (*PermissionGroup, error) {
	var out struct {
		Group *PermissionGroup `json:"permission_group"`
	}
	if err := c.do(ctx, http.MethodPost, groupsPath(orgID), in, &out); err != nil {
		return nil, err
	}

	return out.Group, nil
}

// UpdatePermissionGroup renames the group and/or changes its level; in holds
// only the fields to change.
func (c *Client) UpdatePermissionGroup(ctx context.Context, orgID, groupID string, in map[string]any) (*PermissionGroup, error) {
	var out struct {
		Group *PermissionGroup `json:"permission_group"`
	}
	if err := c.do(ctx, http.MethodPatch, groupPath(orgID, groupID), in, &out); err != nil {
		return nil, err
	}

	return out.Group, nil
}

// DeletePermissionGroup deletes an empty group; one with members answers 409
// group_not_empty.
func (c *Client) DeletePermissionGroup(ctx context.Context, orgID, groupID string) error {
	return c.do(ctx, http.MethodDelete, groupPath(orgID, groupID), nil, nil)
}

// AddPermissionGroupMember puts a member of the organization into the group.
// Idempotent: added is false when they already were in it.
func (c *Client) AddPermissionGroupMember(ctx context.Context, orgID, groupID string, userID int64) (bool, error) {
	var out struct {
		Added bool `json:"added"`
	}

	err := c.do(ctx, http.MethodPut, groupPath(orgID, groupID)+"/members/"+strconv.FormatInt(userID, 10), nil, &out)

	return out.Added, err
}

// RemovePermissionGroupMember takes the user out of the group; a user not in
// it answers 404.
func (c *Client) RemovePermissionGroupMember(ctx context.Context, orgID, groupID string, userID int64) error {
	return c.do(ctx, http.MethodDelete, groupPath(orgID, groupID)+"/members/"+strconv.FormatInt(userID, 10), nil, nil)
}
