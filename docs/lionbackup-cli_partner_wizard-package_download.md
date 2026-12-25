## lionbackup-cli partner wizard-package download

Downloads the partner's lionbackup Wizard package

### Synopsis

Downloads a ZIP with the published lionbackup Wizard, the partner's signed branding and its logo. The package is built anew on every call, at most five a minute.
With --install-code and the project of the code (--project-id, or the configured project), the package also carries the installation code, which the Wizard fills in and deletes after redeeming it. That needs a write role in the project, and the project's organization must be an active customer of the partner.
--os is required without an installation code; with one it must match the code's. The code is read from a file (@path) or from stdin (-), never from the command line, and is sent in a header so that it stays out of access logs.
Without --output, the file is saved in the current directory under the name the API suggests. An existing file is only overwritten with --force.

```
lionbackup-cli partner wizard-package download [flags]
```

### Examples

```
  Download the Windows package of the partner organization with ID xxx
  $ lionbackup-cli partner wizard-package download --organization-id xxx --os Windows

  Download a Linux package that installs with the code in code.txt for the project with ID yyy
  $ lionbackup-cli partner wizard-package download --organization-id xxx --os Linux --project-id yyy --install-code @./code.txt --output wizard-linux.zip

  Type the installation code (hidden input on a terminal)
  $ lionbackup-cli partner wizard-package download --organization-id xxx --project-id yyy --install-code -
```

### Options

```
      --force[=true|false]       Overwrite an existing file
  -h, --help[=true|false]        Help for "lionbackup-cli partner wizard-package download"
      --install-code secret      Install-Code. Use @<file> to read from a file (example: @./secret.txt), or - to read from stdin (hidden input on a terminal). Literal values are not supported. An open installation code of the project (--project-id), as created for it
      --organization-id string   ID of the partner organization
      --os string                Platform of the lionbackup Wizard: Windows or Linux. Required without --install-code
      --output string            Path of the ZIP. If unset, the name the API suggests, in the current directory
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

* [lionbackup-cli partner wizard-package](./lionbackup-cli_partner_wizard-package.md)	 - Provides the partner's lionbackup Wizard package

