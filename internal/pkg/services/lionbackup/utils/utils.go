// Package utils holds helpers shared by the lionbackup commands.
package utils

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

// ProjectNameGetter reads a project; *sdk.Client implements it.
type ProjectNameGetter interface {
	GetProject(ctx context.Context, id string) (*sdk.Project, error)
}

// GetProjectName returns the project's name, for confirmation prompts and
// messages.
func GetProjectName(ctx context.Context, apiClient ProjectNameGetter, projectID string) (string, error) {
	project, err := apiClient.GetProject(ctx, projectID)
	if err != nil {
		return "", fmt.Errorf("get project: %w", err)
	}

	if project == nil {
		return "", fmt.Errorf("response is nil")
	}

	return project.Name, nil
}

// ZoneLister lists the zones; *sdk.Client implements it.
type ZoneLister interface {
	Zones(ctx context.Context) ([]sdk.Zone, error)
}

// ResolveZoneID turns a zone given by name (as "zone list" shows it, case
// ignored) or by ID into the zone's ID.
func ResolveZoneID(ctx context.Context, apiClient ZoneLister, nameOrID string) (string, error) {
	zones, err := apiClient.Zones(ctx)
	if err != nil {
		return "", fmt.Errorf("list zones: %w", err)
	}

	for i := range zones {
		if zones[i].ID == nameOrID || strings.EqualFold(zones[i].Name, nameOrID) {
			return zones[i].ID, nil
		}
	}

	names := make([]string, 0, len(zones))
	for i := range zones {
		names = append(names, zones[i].Name)
	}

	return "", fmt.Errorf("no zone %q, available zones: %s", nameOrID, strings.Join(names, ", "))
}

// ParseUserID parses the numeric ID of a user, as the member commands list it.
func ParseUserID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("must be a positive whole number")
	}

	return id, nil
}

// ValidateUserID validates a user ID argument.
func ValidateUserID(value string) error {
	_, err := ParseUserID(value)
	return err
}

// ValidateUUID validates a UUID argument.
func ValidateUUID(value string) error {
	_, err := uuid.Parse(value)
	if err != nil {
		return fmt.Errorf("parse %q as UUID: %w", value, err)
	}

	return nil
}

// Limit cuts a list to at most limit entries; nil keeps it whole.
func Limit[T any](items []T, limit *int64) []T {
	if limit != nil && int64(len(items)) > *limit {
		return items[:*limit]
	}

	return items
}

// PtrString returns the value of s, or def for nil.
func PtrString(s *string, def string) string {
	if s == nil {
		return def
	}

	return *s
}
