package remove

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

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		organizationIdFlag: testOrganizationId,
		groupIdFlag:        testGroupId,
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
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
			description: "base",
			argValues:   []string{"42"},
			flagValues:  fixtureFlagValues(),
			isValid:     true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
				OrganizationId:  testOrganizationId,
				GroupId:         testGroupId,
				UserId:          42,
			},
		},
		{
			description: "no arguments",
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "user id negative",
			argValues:   []string{"-1"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "user id not numeric",
			argValues:   []string{"abc"},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "group id missing",
			argValues:   []string{"42"},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				delete(flagValues, groupIdFlag)
			}),
			isValid: false,
		},
		{
			description: "organization id invalid",
			argValues:   []string{"42"},
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[organizationIdFlag] = "invalid-uuid"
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
