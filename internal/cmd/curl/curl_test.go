package curl

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/spf13/viper"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

var testURL = "https://api.lionbackup.cloud/api/v1/foo?bar=baz"
var testToken = "auth-token"

func fixtureArgValues(mods ...func(argValues []string)) []string {
	argValues := []string{
		testURL,
	}
	for _, mod := range mods {
		mod(argValues)
	}

	return argValues
}

func fixtureFlagValues(mods ...func(flagValues map[string]string)) map[string]string {
	flagValues := map[string]string{
		requestMethodFlag.Name():   "post",
		headerFlag:                 "Test-header-1: Test value 1",
		dataFlag:                   "data",
		includeResponseHeadersFlag: "true",
		failOnHTTPErrorFlag:        "true",
		outputFileFlag:             "./output.txt",
	}
	for _, mod := range mods {
		mod(flagValues)
	}

	return flagValues
}

func fixtureInputModel(mods ...func(model *inputModel)) *inputModel {
	model := &inputModel{
		URL:                    testURL,
		RequestMethod:          "POST",
		Headers:                []string{"Test-header-1: Test value 1"},
		Data:                   utils.Ptr("data"),
		IncludeResponseHeaders: true,
		FailOnHTTPError:        true,
		OutputFile:             utils.Ptr("./output.txt"),
	}
	for _, mod := range mods {
		mod(model)
	}

	return model
}

func fixtureRequest(mods ...func(request *http.Request)) *http.Request {
	req, err := http.NewRequest("POST", testURL, bytes.NewBufferString("data"))
	req.Header.Set("Test-header-1", "Test value 1")

	if err != nil {
		panic(err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", testToken))

	for _, mod := range mods {
		mod(req)
	}

	return req
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		description      string
		argValues        []string
		flagValues       map[string]string
		headerFlagValues []string
		allowedURLDomain string
		isValid          bool
		expectedModel    *inputModel
	}{
		{
			description:   "base",
			argValues:     fixtureArgValues(),
			flagValues:    fixtureFlagValues(),
			isValid:       true,
			expectedModel: fixtureInputModel(),
		},
		{
			description: "no arg values",
			argValues:   []string{},
			flagValues:  fixtureFlagValues(),
			isValid:     false,
		},
		{
			description: "no flag values",
			argValues:   fixtureArgValues(),
			flagValues:  map[string]string{},
			isValid:     true,
			expectedModel: &inputModel{
				URL:           testURL,
				RequestMethod: "GET",
			},
		},
		{
			description: "invalid URL 1",
			argValues: []string{
				"",
			},
			flagValues: fixtureFlagValues(),
			isValid:    false,
		},
		{
			description: "invalid URL 2",
			argValues: []string{
				"foo",
			},
			flagValues: fixtureFlagValues(),
			isValid:    false,
		},
		{
			description: "URL outside STACKIT",
			argValues: []string{
				"https://www.example.website.com/",
			},
			flagValues:       fixtureFlagValues(),
			allowedURLDomain: "",
			isValid:          true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.URL = "https://www.example.website.com/"
			}),
		},
		{
			description: "hostname suffix without domain boundary",
			argValues: []string{
				"https://suspiciouslionbackup.cloud/",
			},
			flagValues:       fixtureFlagValues(),
			allowedURLDomain: "lionbackup.cloud",
			isValid:          false,
		},
		{
			description: "invalid method 1",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[requestMethodFlag.Name()] = ""
			}),
			isValid: false,
		},
		{
			description: "invalid method 2",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[requestMethodFlag.Name()] = "foo"
			}),
			isValid: false,
		},
		{
			description: "invalid method 3",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[requestMethodFlag.Name()] = " GET"
			}),
			isValid: false,
		},
		{
			description: "valid method 1",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[requestMethodFlag.Name()] = "put"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.RequestMethod = "PUT"
			}),
		},
		{
			description: "valid method 2",
			argValues:   fixtureArgValues(),
			flagValues: fixtureFlagValues(func(flagValues map[string]string) {
				flagValues[requestMethodFlag.Name()] = "pAtCh"
			}),
			isValid: true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.RequestMethod = "PATCH"
			}),
		},
		{
			description:      "repeated header flags",
			argValues:        fixtureArgValues(),
			flagValues:       fixtureFlagValues(),
			headerFlagValues: []string{"Test-header-2: Test value 2", "Test-header-3: Test value 3"},
			isValid:          true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Headers = append(
					model.Headers,
					"Test-header-2: Test value 2",
					"Test-header-3: Test value 3",
				)
			}),
		},
		{
			description:      "header with commas and quotes",
			argValues:        fixtureArgValues(),
			flagValues:       fixtureFlagValues(),
			headerFlagValues: []string{`Accept: text/html, application/json;q="0.9"`},
			isValid:          true,
			expectedModel: fixtureInputModel(func(model *inputModel) {
				model.Headers = append(model.Headers, `Accept: text/html, application/json;q="0.9"`)
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			requestMethodFlag.Reset()

			params := testparams.NewTestParams()
			cmd := NewCmd(params.CmdParams)

			err := globalflags.Configure(cmd.Flags())
			if err != nil {
				t.Fatalf("configure global flags: %v", err)
			}

			viper.Reset()
			viper.Set(config.AllowedUrlDomainKey, tt.allowedURLDomain)

			for flag, value := range tt.flagValues {
				err := cmd.Flags().Set(flag, value)
				if err != nil {
					if !tt.isValid {
						return
					}

					t.Fatalf("setting flag --%s=%s: %v", flag, value, err)
				}
			}

			for _, value := range tt.headerFlagValues {
				err := cmd.Flags().Set(headerFlag, value)
				if err != nil {
					if !tt.isValid {
						return
					}

					t.Fatalf("setting flag --%s=%s: %v", headerFlag, value, err)
				}
			}

			err = cmd.ValidateArgs(tt.argValues)
			if err != nil {
				if !tt.isValid {
					return
				}

				t.Fatalf("error validating args: %v", err)
			}

			err = cmd.ValidateRequiredFlags()
			if err != nil {
				if !tt.isValid {
					return
				}

				t.Fatalf("error validating flags: %v", err)
			}

			model, err := parseInput(params.Printer, cmd, tt.argValues)
			if err != nil {
				if !tt.isValid {
					return
				}

				t.Fatalf("error parsing input: %v", err)
			}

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

func TestBuildRequest(t *testing.T) {
	defaultReq, err := http.NewRequest("GET", testURL, http.NoBody)
	if err != nil {
		t.Fatalf("failed to create new request: %v", err)
	}

	defaultReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", testToken))

	tests := []struct {
		description     string
		model           *inputModel
		isValid         bool
		expectedRequest *http.Request
	}{
		{
			description:     "base",
			model:           fixtureInputModel(),
			isValid:         true,
			expectedRequest: fixtureRequest(),
		},
		{
			description: "default values",
			model: &inputModel{
				URL:           testURL,
				RequestMethod: "GET",
			},
			isValid:         true,
			expectedRequest: defaultReq,
		},
		{
			description: "invalid header 1",
			model: fixtureInputModel(func(model *inputModel) {
				model.Headers = append(model.Headers, "foo")
			}),
			isValid: false,
		},
		{
			description: "invalid header 2",
			model: fixtureInputModel(func(model *inputModel) {
				model.Headers = append(model.Headers, "foo bar")
			}),
			isValid: false,
		},
		{
			description: "invalid header 3",
			model: fixtureInputModel(func(model *inputModel) {
				model.Headers = append(model.Headers, "foo:")
			}),
			isValid: false,
		},
		{
			description: "header without a space after the colon",
			model: fixtureInputModel(func(model *inputModel) {
				model.Headers = append(model.Headers, "Test-header-2:a: b")
			}),
			expectedRequest: fixtureRequest(func(request *http.Request) {
				request.Header.Set("Test-header-2", "a: b")
			}),
			isValid: true,
		},
		{
			description: "header without a name",
			model: fixtureInputModel(func(model *inputModel) {
				model.Headers = append(model.Headers, ": value")
			}),
			isValid: false,
		},
		{
			description: "extra headers 1",
			model: fixtureInputModel(func(model *inputModel) {
				model.Headers = append(
					model.Headers,
					"Test-header-2: Test value 2",
					"Test-header-3: Test value 3",
				)
			}),
			isValid: true,
			expectedRequest: fixtureRequest(func(request *http.Request) {
				request.Header.Set("Test-header-2", "Test value 2")
				request.Header.Set("Test-header-3", "Test value 3")
			}),
		},
		{
			description: "extra headers 2",
			model: fixtureInputModel(func(model *inputModel) {
				model.Headers = append(
					model.Headers,
					"Test-header-2: Test value 2",
					"Test-header-3: Test value 3",
					"Test-header-2: Test value 4",
				)
			}),
			isValid: true,
			expectedRequest: fixtureRequest(func(request *http.Request) {
				request.Header.Set("Test-header-2", "Test value 4")
				request.Header.Set("Test-header-3", "Test value 3")
			}),
		},
		{
			description: "extra headers 3",
			model: fixtureInputModel(func(model *inputModel) {
				model.Headers = append(
					model.Headers,
					"Test-header-2: Test value 2",
					"Test-header-3: Test value 3",
					"Authorization: Test value 4",
				)
			}),
			isValid: true,
			expectedRequest: fixtureRequest(func(request *http.Request) {
				request.Header.Set("Test-header-2", "Test value 2")
				request.Header.Set("Test-header-3", "Test value 3")
				request.Header.Set("Authorization", "Test value 4")
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			request, err := buildRequest(tt.model, testToken)
			if err != nil {
				if !tt.isValid {
					return
				}

				t.Fatalf("error building request: %v", err)
			}

			diff := cmp.Diff(request, tt.expectedRequest,
				cmp.AllowUnexported(http.Request{}),
				cmpopts.IgnoreFields(http.Request{}, "GetBody"), // Function, not relevant for the test
				cmp.Comparer(func(x, y *bytes.Buffer) bool { // Used to compare request bodies
					xBytes := x.Bytes()
					yBytes := y.Bytes()
					return bytes.Equal(xBytes, yBytes)
				}),
				cmpopts.EquateComparable(context.Background()),
			)
			if diff != "" {
				t.Fatalf("Data does not match: %s", diff)
			}
		})
	}
}

func TestOutputResponse(t *testing.T) {
	type args struct {
		model *inputModel
		resp  *http.Response
	}

	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name:    "empty",
			args:    args{},
			wantErr: true,
		},
		{
			name: "http response as argument",
			args: args{
				model: fixtureInputModel(),
				resp:  &http.Response{Body: http.NoBody},
			},
			wantErr: false,
		},
		{
			name: "refused token",
			args: args{
				model: fixtureInputModel(),
				resp: &http.Response{
					StatusCode: http.StatusUnauthorized,
					Body:       io.NopCloser(strings.NewReader(`{"error":"invalid_token"}`)),
				},
			},
			wantErr: true,
		},
		{
			name: "other API error is output",
			args: args{
				model: fixtureInputModel(),
				resp: &http.Response{
					StatusCode: http.StatusForbidden,
					Body:       io.NopCloser(strings.NewReader(`{"error":"permission_denied"}`)),
				},
			},
			wantErr: false,
		},
	}

	params := testparams.NewTestParams()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := outputResponse(params.Printer, tt.args.model, tt.args.resp); (err != nil) != tt.wantErr {
				t.Errorf("outputResponse() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.args.model != nil {
				if _, err := os.Stat(*tt.args.model.OutputFile); err == nil {
					if err := os.Remove(*tt.args.model.OutputFile); err != nil {
						t.Errorf("remove output file error = %v", err)
					}
				}
			}
		})
	}
}

type fakeTokens struct {
	accessErr, renewErr error
	renewals            int
}

func (f *fakeTokens) AccessToken(context.Context) (string, error) { return "old", f.accessErr }

func (f *fakeTokens) RenewAccessToken(context.Context, string) (string, error) {
	f.renewals++
	return "new", f.renewErr
}

func TestDoRequest(t *testing.T) {
	errOffline := errors.New("dial tcp: no route to host")

	tests := []struct {
		description  string
		tokens       *fakeTokens
		headers      []string
		accepted     string
		wantStatus   int
		wantRequests int
		wantRenewals int
		wantErr      error
	}{
		{description: "token accepted", tokens: &fakeTokens{}, accepted: "Bearer old", wantStatus: 200, wantRequests: 1},
		{description: "cached token refused, key valid", tokens: &fakeTokens{}, accepted: "Bearer new", wantStatus: 200, wantRequests: 2, wantRenewals: 1},
		{description: "both refused", tokens: &fakeTokens{}, accepted: "Bearer other", wantStatus: 401, wantRequests: 2, wantRenewals: 1},
		{description: "no key to renew with", tokens: &fakeTokens{renewErr: sdk.ErrNoCredentials}, accepted: "Bearer other", wantStatus: 401, wantRequests: 1, wantRenewals: 1},
		{description: "own Authorization header", tokens: &fakeTokens{}, headers: []string{"Authorization: Bearer own"}, accepted: "Bearer other", wantStatus: 401, wantRequests: 1},
		{description: "network failure is not a missing login", tokens: &fakeTokens{accessErr: errOffline}, wantErr: errOffline},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			requests := 0

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++

				body, _ := io.ReadAll(r.Body)
				if string(body) != "data" {
					t.Errorf("request %d has the body %q", requests, body)
				}

				if r.Header.Get("Authorization") != tt.accepted {
					w.WriteHeader(http.StatusUnauthorized)
				}
			}))
			defer srv.Close()

			model := &inputModel{URL: srv.URL, RequestMethod: http.MethodPost, Headers: tt.headers, Data: utils.Ptr("data")}

			resp, err := doRequest(context.Background(), srv.Client(), tt.tokens, model)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got error %v, want %v", err, tt.wantErr)
			}

			if err != nil {
				return
			}

			defer func() { _ = resp.Body.Close() }()

			if resp.StatusCode != tt.wantStatus || requests != tt.wantRequests || tt.tokens.renewals != tt.wantRenewals {
				t.Errorf("status %d, %d requests, %d renewals; want %d, %d, %d",
					resp.StatusCode, requests, tt.tokens.renewals, tt.wantStatus, tt.wantRequests, tt.wantRenewals)
			}
		})
	}
}
