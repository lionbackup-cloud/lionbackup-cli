## lionbackup-cli organization partner accept

Accepts a partner's invitation for an organization

### Synopsis

Links the organization to the partner whose invitation code is given. Only the organization's owner may accept, and only when the invitation was made out to the e-mail address of the service account's owner.
The link is active at once, but gives the partner no access yet: add the partner's technicians with "lionbackup-cli organization partner member add" and release projects to them through a permission group.
The code has the form XXXX-XXXX-XXXX-XXXX; dashes, spaces and case do not matter.

```
lionbackup-cli organization partner accept [flags]
```

### Examples

```
  Accept the partner invitation with the code ABCD-EFGH-JKLM-NPQR for the organization with ID xxx
  $ lionbackup-cli organization partner accept --organization-id xxx --code ABCD-EFGH-JKLM-NPQR
```

### Options

```
      --code string              Invitation code the partner gave you
  -h, --help[=true|false]        Help for "lionbackup-cli organization partner accept"
      --organization-id string   Organization ID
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

* [lionbackup-cli organization partner](./lionbackup-cli_organization_partner.md)	 - Manages the partner of an organization

