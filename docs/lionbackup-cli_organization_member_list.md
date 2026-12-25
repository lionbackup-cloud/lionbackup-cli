## lionbackup-cli organization member list

Lists the members of an organization

### Synopsis

Lists the members of an organization with their organization role, ordered by e-mail address.
Readable by the organization's owners and admins and by the owners of one of its projects. The ID is the user ID the other member commands take.

```
lionbackup-cli organization member list [flags]
```

### Examples

```
  List the members of the organization with ID xxx
  $ lionbackup-cli organization member list --organization-id xxx

  List up to 10 members of the organization with ID xxx in JSON format
  $ lionbackup-cli organization member list --organization-id xxx --limit 10 --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli organization member list"
      --limit int                Maximum number of entries to list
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

* [lionbackup-cli organization member](./lionbackup-cli_organization_member.md)	 - Manages organization members

