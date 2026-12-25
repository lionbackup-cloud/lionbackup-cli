## lionbackup-cli partner invitation

Manages partner invitation links

### Synopsis

Provides functionality for the partner's invitation links.
An invitation is a one-time code for one account, valid for 14 days. The owner of the customer organization accepts it and so links the organization to the partner.

```
lionbackup-cli partner invitation [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli partner invitation"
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

* [lionbackup-cli partner](./lionbackup-cli_partner.md)	 - Manages a partner organization
* [lionbackup-cli partner invitation create](./lionbackup-cli_partner_invitation_create.md)	 - Creates an invitation link
* [lionbackup-cli partner invitation describe](./lionbackup-cli_partner_invitation_describe.md)	 - Shows details of an invitation link
* [lionbackup-cli partner invitation list](./lionbackup-cli_partner_invitation_list.md)	 - Lists the partner's invitation links
* [lionbackup-cli partner invitation revoke](./lionbackup-cli_partner_invitation_revoke.md)	 - Revokes an invitation link

