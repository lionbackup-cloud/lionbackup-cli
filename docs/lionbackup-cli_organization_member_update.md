## lionbackup-cli organization member update

Changes the organization role of a member

### Synopsis

Changes the organization role of a member. Only an organization owner may change roles, so that no admin can make anyone owner.
The last owner keeps the role. The role "member" grants nothing on its own. Technicians of the organization's partner are managed with "lionbackup-cli organization partner member".
The user ID is the ID that "lionbackup-cli organization member list" shows.

```
lionbackup-cli organization member update USER_ID [flags]
```

### Examples

```
  Make the user with ID 42 an admin of the organization with ID xxx
  $ lionbackup-cli organization member update 42 --organization-id xxx --role admin
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli organization member update"
      --organization-id string   Organization ID
      --role string              New organization role (one of: [owner, admin, writer, reader, billing, auditor, network, member])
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

