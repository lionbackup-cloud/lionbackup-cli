## lionbackup-cli config unset

Unsets CLI configuration options

### Synopsis

Unsets CLI configuration options, undoing past usages of the `lionbackup-cli config set` command.

```
lionbackup-cli config unset [flags]
```

### Examples

```
  Unset the project ID stored in your configuration
  $ lionbackup-cli config unset --project-id

  Use the production API and token endpoint again
  $ lionbackup-cli config unset --api-custom-endpoint --token-custom-endpoint
```

### Options

```
      --allowed-url-domain[=true|false]      Domain name, used for the verification of the custom endpoints and of the URLs given to the curl command. If unset, defaults to lionbackup.cloud
      --api-custom-endpoint[=true|false]     lionbackup API base URL. If unset, uses the default base URL https://api.lionbackup.cloud/api/v1
      --assume-yes[=true|false]              If set, skips all confirmation prompts
      --async[=true|false]                   Configuration option to run commands asynchronously
  -h, --help[=true|false]                    Help for "lionbackup-cli config unset"
      --output-format[=true|false]           Output format
      --project-id[=true|false]              Project ID
      --token-custom-endpoint[=true|false]   Custom token endpoint. If unset, uses the default token endpoint https://authentik.prod.lionbackup.cloud/application/o/token/
      --verbosity[=true|false]               Verbosity of the CLI
```

### SEE ALSO

* [lionbackup-cli config](./lionbackup-cli_config.md)	 - Provides functionality for CLI configuration options

