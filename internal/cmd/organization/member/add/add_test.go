package add

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

var testOrganizationId = uuid.NewString()

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		organizationIdFlag: testOrganizationId,
		emailFlag:          "anna@example.com",
		roleFlag:           "admin",
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
		OrganizationId:  testOrganizationId,
		Email:           "anna@example.com",
		Role:            utils.Ptr("admin"),
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		description   string
		argValues     []string
		flagValues    map[string]string
		isValid       bool
		expectedModel *inputModel
	}{
		{
			description:   "base",
			flagValues:    fixtureFlagValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "without role",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, roleFlag)
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Role = nil
			}),
		},
		{
			description: "no values",
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "argument given",
			argValues:   []string{"anna@example.com"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "organization id missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, organizationIdFlag)
			}),
			isValid: false,
		},
		{
			description: "email missing",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, emailFlag)
			}),
			isValid: false,
		},
		{
			description: "email invalid",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[emailFlag] = "anna"
			}),
			isValid: false,
		},
		{
			description: "role member is the default, not a choice",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[roleFlag] = "member"
			}),
			isValid: false,
		},
		{
			description: "role unknown",
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[roleFlag] = "editor"
			}),
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}

type fakeAPI struct {
	inviteErr error
	updateErr error
	removeErr error

	invited bool
	updated *string
	removed *int64
}

func (f *fakeAPI) InviteMember(_ context.Context, _, email string) (*sdk.Member, error) {
	if f.inviteErr != nil {
		return nil, f.inviteErr
	}

	f.invited = true

	return &sdk.Member{ID: 42, Email: utils.Ptr(email), Role: "member"}, nil
}

func (f *fakeAPI) UpdateMember(_ context.Context, _ string, userID int64, role string) (*sdk.Member, error) {
	if f.updateErr != nil {
		return nil, f.updateErr
	}

	f.updated = &role

	return &sdk.Member{ID: userID, Role: role}, nil
}

func (f *fakeAPI) RemoveMember(_ context.Context, _ string, userID int64) error {
	f.removed = &userID
	return f.removeErr
}

func TestAddMember(t *testing.T) {
	tests := []struct {
		description   string
		model         *inputModel
		api           *fakeAPI
		wantErr       bool
		wantRole      string
		wantUpdated   bool
		wantRemovedID *int64
	}{
		{
			description: "invite only",
			model:       fixtureInputModel(func(model *inputModel) { model.Role = nil }),
			api:         &fakeAPI{},
			wantRole:    "member",
		},
		{
			description: "invite and set the role",
			model:       fixtureInputModel(),
			api:         &fakeAPI{},
			wantRole:    "admin",
			wantUpdated: true,
		},
		{
			description: "invitation fails",
			model:       fixtureInputModel(),
			api:         &fakeAPI{inviteErr: &sdk.APIError{Status: 422, Code: "user_not_registered"}},
			wantErr:     true,
		},
		{
			description:   "role fails, the user is removed again",
			model:         fixtureInputModel(),
			api:           &fakeAPI{updateErr: &sdk.APIError{Status: 403, Code: "permission_denied"}},
			wantErr:       true,
			wantRemovedID: utils.Ptr(int64(42)),
		},
		{
			description:   "role fails and removing fails too",
			model:         fixtureInputModel(),
			api:           &fakeAPI{updateErr: fmt.Errorf("boom"), removeErr: fmt.Errorf("boom again")},
			wantErr:       true,
			wantRemovedID: utils.Ptr(int64(42)),
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			member, err := addMember(context.Background(), params.Printer, tt.api, tt.model)
			if (err != nil) != tt.wantErr {
				t.Fatalf("addMember() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && member.Role != tt.wantRole {
				t.Errorf("role = %q, want %q", member.Role, tt.wantRole)
			}

			if (tt.api.updated != nil) != tt.wantUpdated {
				t.Errorf("updated = %v, want %v", tt.api.updated != nil, tt.wantUpdated)
			}

			switch {
			case tt.wantRemovedID == nil && tt.api.removed != nil:
				t.Errorf("removed user %d, want no removal", *tt.api.removed)
			case tt.wantRemovedID != nil && (tt.api.removed == nil || *tt.api.removed != *tt.wantRemovedID):
				t.Errorf("removed = %v, want %d", tt.api.removed, *tt.wantRemovedID)
			}
		})
	}
}

func TestOutputResult(t *testing.T) {
	tests := []struct {
		description string
		model       *inputModel
		member      *sdk.Member
		wantErr     bool
	}{
		{
			description: "nil response",
			model:       fixtureInputModel(),
			wantErr:     true,
		},
		{
			description: "nil global flags",
			model:       &inputModel{},
			member:      &sdk.Member{},
			wantErr:     true,
		},
		{
			description: "without e-mail in the answer",
			model:       fixtureInputModel(),
			member:      &sdk.Member{ID: 42, Role: "admin"},
		},
		{
			description: "base",
			model:       fixtureInputModel(),
			member:      &sdk.Member{ID: 42, Email: utils.Ptr("anna@example.com"), Role: "admin"},
		},
		{
			description: "json",
			model: fixtureInputModel(func(model *inputModel) {
				model.OutputFormat = print.JSONOutputFormat
			}),
			member: &sdk.Member{ID: 42},
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			err := outputResult(params.Printer, tt.model, tt.member)
			if (err != nil) != tt.wantErr {
				t.Errorf("outputResult() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
