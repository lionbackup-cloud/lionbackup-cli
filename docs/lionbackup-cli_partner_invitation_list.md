## lionbackup-cli partner invitation list

Lists the partner's invitation links

### Synopsis

Lists the partner's newest 200 invitation links, newest first: open, redeemed, revoked and expired ones alike. The code itself is never shown again, only its last four characters.

```
lionbackup-cli partner invitation list [flags]
```

### Examples

```
  List the invitations of the partner organization with ID xxx
  $ lionbackup-cli partner invitation list --organization-id xxx

  List the ten newest invitations in JSON format
  $ lionbackup-cli partner invitation list --organization-id xxx --limit 10 --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli partner invitation list"
      --limit int                Maximum number of entries to list
      --organization-id string   ID of the partner organization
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

* [lionbackup-cli partner invitation](./lionbackup-cli_partner_invitation.md)	 - Manages partner invitation links

