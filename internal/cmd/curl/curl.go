package curl

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"os"
	"strings"
	"time"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/client"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"

	"github.com/spf13/cobra"
)

const (
	headerFlag                 = "header"
	dataFlag                   = "data"
	includeResponseHeadersFlag = "include"
	failOnHTTPErrorFlag        = "fail"
	outputFileFlag             = "output"
)

const (
	urlArg = "URL"
)

var requestMethodFlag = flags.StringEnumFlag(
	"request",
	[]string{
		http.MethodGet,
		http.MethodHead,
		http.MethodPost,
		http.MethodPut,
		http.MethodPatch,
		http.MethodDelete,
		http.MethodConnect,
		http.MethodOptions,
		http.MethodTrace,
	},
	"HTTP method, defaults to GET",
	flags.StringEnumIgnoreCase[string](),
	flags.StringEnumDefaultValue(http.MethodGet),
	flags.StringEnumShortHand[string]("X"),
)

type inputModel struct {
	URL                    string
	RequestMethod          string
	Headers                []string
	Data                   *string
	IncludeResponseHeaders bool
	FailOnHTTPError        bool
	OutputFile             *string
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   fmt.Sprintf("curl %s", urlArg),
		Short: "Executes an authenticated HTTP request to an endpoint",
		Long:  "Executes an HTTP request to an endpoint, using the authentication provided by the CLI.",
		Example: examples.Build(
			examples.NewExample(
				"Get all the zones via GET request to https://api.lionbackup.cloud/api/v1/zones",
				"$ lionbackup-cli curl https://api.lionbackup.cloud/api/v1/zones",
			),
			examples.NewExample(
				`Get the project with ID xxx via GET request to https://api.lionbackup.cloud/api/v1/projects/xxx, write complete response (headers and body) to file "./output.txt"`,
				"$ lionbackup-cli curl https://api.lionbackup.cloud/api/v1/projects/xxx --include --output ./output.txt",
			),
			examples.NewExample(
				`Create a new project in the organization with ID xxx via POST request to https://api.lionbackup.cloud/api/v1/organizations/xxx/projects with payload from file "./payload.json"`,
				`$ lionbackup-cli curl https://api.lionbackup.cloud/api/v1/organizations/xxx/projects -X POST -H "Content-Type: application/json" --data @./payload.json`,
			),
			examples.NewExample(
				`Get the API's OpenAPI description, fail if server returns error (such as 403 Forbidden)`,
				`$ lionbackup-cli curl https://api.lionbackup.cloud/api/v1/openapi.yaml --fail`,
			),
		),
		Args: args.SingleArg(urlArg, utils.ValidateURLDomain),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			bearerToken, err := getBearerToken(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			req, err := buildRequest(model, bearerToken)
			if err != nil {
				return err
			}

			client := http.Client{
				Timeout: 30 * time.Second,
			}

			resp, err := client.Do(req)
			if err != nil {
				return fmt.Errorf("do request: %w", err)
			}

			defer func() {
				closeErr := resp.Body.Close()
				if closeErr != nil {
					err = fmt.Errorf("close response body: %w", closeErr)
				}
			}()

			err = outputResponse(params.Printer, model, resp)
			if err != nil {
				return err
			}

			if model.FailOnHTTPError && resp.StatusCode >= 400 {
				os.Exit(22)
			}

			return nil
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	requestMethodFlag.Register(cmd.Flags())

	headerFlagUsage := `Custom headers to include in the request, can be specified multiple times. If the "Authorization" header is set, it will override the authentication provided by the CLI`
	cmd.Flags().StringSliceP(headerFlag, "H", []string{}, headerFlagUsage)
	cmd.Flags().Var(flags.ReadFromFileFlag(), dataFlag, `Content to include in the request body. Can be a string or a file path prefixed with "@"`)
	cmd.Flags().Bool(includeResponseHeadersFlag, false, "If set, response headers are added to the output")
	cmd.Flags().Bool(failOnHTTPErrorFlag, false, "If set, exits with error 22 if response code is 4XX or 5XX")
	cmd.Flags().String(outputFileFlag, "", "Writes output to provided file instead of printing to console")
}

func parseInput(p *print.Printer, cmd *cobra.Command, inputArgs []string) (*inputModel, error) {
	urlString := inputArgs[0]
	requestMethod := requestMethodFlag.Get()

	model := inputModel{
		URL:                    urlString,
		RequestMethod:          strings.ToUpper(requestMethod),
		Headers:                flags.FlagToStringSliceValue(p, cmd, headerFlag),
		Data:                   flags.FlagToStringPointer(p, cmd, dataFlag),
		IncludeResponseHeaders: flags.FlagToBoolValue(p, cmd, includeResponseHeadersFlag),
		FailOnHTTPError:        flags.FlagToBoolValue(p, cmd, failOnHTTPErrorFlag),
		OutputFile:             flags.FlagToStringPointer(p, cmd, outputFileFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

func getBearerToken(p *print.Printer, cliVersion string) (string, error) {
	apiClient, err := client.ConfigureClient(p, cliVersion)
	if err != nil {
		return "", err
	}

	accessToken, err := apiClient.AccessToken(context.Background())
	if err != nil {
		p.Debug(print.ErrorLevel, "get access token: %v", err)
		return "", &errors.AuthError{}
	}

	return accessToken, nil
}

func buildRequest(model *inputModel, bearerToken string) (*http.Request, error) {
	var body io.Reader = http.NoBody
	if model.Data != nil {
		body = bytes.NewBufferString(*model.Data)
	}

	req, err := http.NewRequest(model.RequestMethod, model.URL, body)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", bearerToken))

	for _, header := range model.Headers {
		headerSplit := strings.SplitN(header, ": ", 2)
		if len(headerSplit) != 2 {
			return nil, fmt.Errorf("badly formatted header %q", header)
		}

		req.Header.Set(headerSplit[0], headerSplit[1])
	}

	return req, nil
}

func outputResponse(p *print.Printer, model *inputModel, resp *http.Response) error {
	if resp == nil {
		return fmt.Errorf("http response is empty")
	}

	output := make([]byte, 0)
	if model.IncludeResponseHeaders {
		respHeader, err := httputil.DumpResponse(resp, false)
		if err != nil {
			return fmt.Errorf("print response headers: %w", err)
		}

		output = append(output, respHeader...)
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode == http.StatusUnauthorized && strings.Contains(string(respBody), `"invalid_token"`) {
		return &errors.AuthError{}
	}

	var prettyJSON bytes.Buffer
	if json.Valid(respBody) {
		if err := json.Indent(&prettyJSON, respBody, "", "  "); err == nil {
			respBody = prettyJSON.Bytes()
		} // if indenting fails, fall back to original body
	}

	output = append(output, respBody...)

	if model.OutputFile == nil {
		p.Outputln(string(output))
	} else {
		err = os.WriteFile(utils.PtrString(model.OutputFile), output, 0o600)
		if err != nil {
			return fmt.Errorf("write output to file: %w", err)
		}
	}

	return nil
}
