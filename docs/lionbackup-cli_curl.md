## lionbackup-cli curl

Executes an authenticated HTTP request to an endpoint

### Synopsis

Executes an HTTP request to an endpoint, using the authentication provided by the CLI.

```
lionbackup-cli curl URL [flags]
```

### Examples

```
  Get all the zones via GET request to https://api.lionbackup.cloud/api/v1/zones
  $ lionbackup-cli curl https://api.lionbackup.cloud/api/v1/zones

  Get the project with ID xxx via GET request to https://api.lionbackup.cloud/api/v1/projects/xxx, write complete response (headers and body) to file "./output.txt"
  $ lionbackup-cli curl https://api.lionbackup.cloud/api/v1/projects/xxx --include --output ./output.txt

  Create a new project in the organization with ID xxx via POST request to https://api.lionbackup.cloud/api/v1/organizations/xxx/projects with payload from file "./payload.json"
  $ lionbackup-cli curl https://api.lionbackup.cloud/api/v1/organizations/xxx/projects -X POST -H "Content-Type: application/json" --data @./payload.json

  Get the API's OpenAPI description, fail if server returns error (such as 403 Forbidden)
  $ lionbackup-cli curl https://api.lionbackup.cloud/api/v1/openapi.yaml --fail
```

### Options

```
      --data string            Content to include in the request body. Can be a string or a file path prefixed with "@"
      --fail[=true|false]      If set, exits with error 22 if response code is 4XX or 5XX
  -H, --header stringArray     Custom headers to include in the request, can be specified multiple times. If the "Authorization" header is set, it will override the authentication provided by the CLI
  -h, --help[=true|false]      Help for "lionbackup-cli curl"
      --include[=true|false]   If set, response headers are added to the output
      --output string          Writes output to provided file instead of printing to console
  -X, --request string         HTTP method, defaults to GET (one of: [GET, HEAD, POST, PUT, PATCH, DELETE, CONNECT, OPTIONS, TRACE]) (default "GET")
```

### Options inherited from parent commands

```
  -y, --assume-yes[=true|false]   If set, skips all confirmation prompts
      --async[=true|false]        If set, runs the command asynchronously
  -o, --output-format string      Output format, (one of: [json, pretty, none, yaml])
  -p, --project-id string         Project ID
      --verbosity string          Verbosity of the CLI, (one of: [debug, info, warning, error]) (default "info")
```

### SEE ALSO

* [lionbackup-cli](./lionbackup-cli.md)	 - Manage lionbackup resources using the command line

