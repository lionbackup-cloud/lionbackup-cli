## lionbackup-cli partner invitation revoke

Revokes an invitation link

### Synopsis

Revokes an open invitation link, so that its code can no longer be accepted. An invitation that was redeemed, revoked or has expired stays as it is.

```
lionbackup-cli partner invitation revoke INVITATION_ID [flags]
```

### Examples

```
  Revoke the invitation with ID yyy of the partner organization with ID xxx
  $ lionbackup-cli partner invitation revoke yyy --organization-id xxx
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli partner invitation revoke"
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

