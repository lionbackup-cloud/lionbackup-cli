## lionbackup-cli organization partner

Manages the partner of an organization

### Synopsis

Manages the link of an organization to its lionbackup partner, as the customer: accept a partner's invitation, see or end the link, and decide which of the partner's technicians are let in.
A partner organization manages its own side with "lionbackup-cli partner".

```
lionbackup-cli organization partner [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli organization partner"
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

* [lionbackup-cli organization](./lionbackup-cli_organization.md)	 - Manages organizations
* [lionbackup-cli organization partner accept](./lionbackup-cli_organization_partner_accept.md)	 - Accepts a partner's invitation for an organization
* [lionbackup-cli organization partner describe](./lionbackup-cli_organization_partner_describe.md)	 - Shows the partner of an organization
* [lionbackup-cli organization partner end](./lionbackup-cli_organization_partner_end.md)	 - Ends the link of an organization to its partner
* [lionbackup-cli organization partner member](./lionbackup-cli_organization_partner_member.md)	 - Manages the partner's technicians in an organization

