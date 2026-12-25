## lionbackup-cli partner

Manages a partner organization

### Synopsis

Provides functionality for the partner side of the lionbackup partner program: profile and logo, invitations, customers, conditions, alerts, documents and the lionbackup Wizard package.
Every command takes the partner organization with --organization-id and is for its owners and admins, unless the command says otherwise.

```
lionbackup-cli partner [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli partner"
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
* [lionbackup-cli partner alerts](./lionbackup-cli_partner_alerts.md)	 - Manages where the partner's alerts go
* [lionbackup-cli partner conditions](./lionbackup-cli_partner_conditions.md)	 - Shows the partner conditions
* [lionbackup-cli partner customer](./lionbackup-cli_partner_customer.md)	 - Manages the partner's customers
* [lionbackup-cli partner document](./lionbackup-cli_partner_document.md)	 - Lists and downloads partner documents
* [lionbackup-cli partner invitation](./lionbackup-cli_partner_invitation.md)	 - Manages partner invitation links
* [lionbackup-cli partner logo](./lionbackup-cli_partner_logo.md)	 - Manages the partner logo
* [lionbackup-cli partner profile](./lionbackup-cli_partner_profile.md)	 - Manages the partner profile
* [lionbackup-cli partner wizard-package](./lionbackup-cli_partner_wizard-package.md)	 - Provides the partner's lionbackup Wizard package

