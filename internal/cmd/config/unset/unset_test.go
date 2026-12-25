package unset

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
)

func fixtureFlagValues(mods ...func(flagValues map[string]bool)) map[string]bool {
	flagValues := map[string]bool{
		asyncFlag:        true,
		outputFormatFlag: true,
		projectIdFlag:    true,
		verbosityFlag:    true,
		assumeYesFlag:    true,

		allowedUrlDomainFlag:    true,
		apiCustomEndpointFlag:   true,
		tokenCustomEndpointFlag: true,
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		Async:        true,
		OutputFormat: true,
		ProjectId:    true,
		Verbosity:    true,
		AssumeYes:    true,

		AllowedUrlDomain:    true,
		APICustomEndpoint:   true,
		TokenCustomEndpoint: true,
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		description   string
		flagValues    map[string]bool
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
			description:   "no values",
			flagValues:    map[string]bool{},
			isValid:       true,
			expectedModel: &inputModel{},
		},
		{
			description: "project id empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[projectIdFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.ProjectId = false
			}),
		},
		{
			description: "allowed url domain empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[allowedUrlDomainFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.AllowedUrlDomain = false
			}),
		},
		{
			description: "api custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[apiCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.APICustomEndpoint = false
			}),
		},
		{
			description: "token custom endpoint empty",
			flagValues: fixtureFlagValues(func(flagValues map[string]bool) {
				flagValues[tokenCustomEndpointFlag] = false
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.TokenCustomEndpoint = false
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()
			cmd := NewCmd(params.CmdParams)

			for flag, value := range tt.flagValues {
				stringBool := fmt.Sprintf("%v", value)

				err := cmd.Flags().Set(flag, stringBool)
				if err != nil {
					if !tt.isValid {
						return
					}

					t.Fatalf("setting flag --%s=%s: %v", flag, stringBool, err)
				}
			}

			err := cmd.ValidateRequiredFlags()
			if err != nil {
				if !tt.isValid {
					return
				}

				t.Fatalf("error validating flags: %v", err)
			}

			model := parseInput(params.Printer, cmd)

			if !tt.isValid {
				t.Fatalf("did not fail on invalid input")
			}

			diff := cmp.Diff(model, tt.expectedModel)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}
