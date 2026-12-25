package delete

import (
	"testing"

	"github.com/google/uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
)

var (
	testOrganizationId = uuid.NewString()
	testGroupId        = uuid.NewString()
)

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
		OrganizationId:  testOrganizationId,
		GroupId:         testGroupId,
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
			argValues:     []string{testGroupId},
			flagValues:    map[string]string{organizationIdFlag: testOrganizationId},
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "no arguments",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     false,
		},
		{
			description: "group id invalid",
			argValues:   []string{"invalid-uuid"},
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     false,
		},
		{
			description: "organization id missing",
			argValues:   []string{testGroupId},
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "organization id invalid",
			argValues:   []string{testGroupId},
			flagValues:  map[string]string{organizationIdFlag: "invalid-uuid"},
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}
