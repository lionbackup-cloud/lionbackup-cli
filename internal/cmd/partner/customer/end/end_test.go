package end

import (
	"testing"

	"github.com/google/uuid"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testutils"
)

var (
	testOrganizationId = uuid.NewString()
	testCustomerOrgId  = uuid.NewString()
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
			argValues:   []string{testCustomerOrgId},
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     true,
			expectedModel: &inputModel{
				GlobalFlagModel: &globalflags.GlobalFlagModel{Verbosity: globalflags.VerbosityDefault},
				OrganizationId:  testOrganizationId,
				CustomerOrgId:   testCustomerOrgId,
			},
		},
		{
			description: "no arguments",
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     false,
		},
		{
			description: "two arguments",
			argValues:   []string{testCustomerOrgId, testCustomerOrgId},
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     false,
		},
		{
			description: "customer id invalid",
			argValues:   []string{"invalid-uuid"},
			flagValues:  map[string]string{organizationIdFlag: testOrganizationId},
			isValid:     false,
		},
		{
			description: "organization id missing",
			argValues:   []string{testCustomerOrgId},
			flagValues:  map[string]string{},
			isValid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			testutils.TestParseInput(t, NewCmd, parseInput, tt.expectedModel, tt.argValues, tt.flagValues, tt.isValid)
		})
	}
}
