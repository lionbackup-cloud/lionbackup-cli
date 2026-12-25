package delete

import (
	"testing"

	"github.com/google/uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
)

var (
	testProjectId = uuid.NewString()
	testTokenId   = uuid.NewString()
)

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
			argValues:   []string{testTokenId},
			flagValues:  map[string]string{globalflags.ProjectIdFlag: testProjectId},
			isValid:     true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{ProjectId: testProjectId, Verbosity: globalflags.VerbosityDefault},
				TokenId:         testTokenId,
			},
		},
		{
			description: "no arguments",
			flagValues:  map[string]string{globalflags.ProjectIdFlag: testProjectId},
			isValid:     false,
		},
		{
			description: "token id invalid",
			argValues:   []string{"invalid-uuid"},
			flagValues:  map[string]string{globalflags.ProjectIdFlag: testProjectId},
			isValid:     false,
		},
		{
			description: "project id missing",
			argValues:   []string{testTokenId},
			flagValues:  map[string]string{},
			isValid:     false,
		},
		{
			description: "project id invalid",
			argValues:   []string{testTokenId},
			flagValues:  map[string]string{globalflags.ProjectIdFlag: "invalid-uuid"},
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}
