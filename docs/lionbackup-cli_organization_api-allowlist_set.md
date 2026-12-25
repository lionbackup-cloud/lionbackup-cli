## lionbackup-cli organization api-allowlist set

Replaces the API allowlist of an organization

### Synopsis

Replaces the whole API allowlist of an organization and its switch in one step: networks not given are removed. Without --enforced the current switch is kept; --enforced=false switches the check off. Organization owners, admins and network members may change it.
Each --network is a CIDR network, optionally followed by "=" and a description, such as "198.51.100.0/24=Office". A single address is written as /32 (IPv4) or /128 (IPv6).
The change is made only on the revision read before (--revision, or the current one); a list changed in the meantime is refused.
Mind your own address: enforcing a list that does not contain the address your requests come from (CLIENT IP in "lionbackup-cli auth whoami") locks the API out for this organization at once, this CLI included. The portal stays reachable to correct the list.

```
lionbackup-cli organization api-allowlist set [flags]
```

### Examples

```
  Enforce an office network and a CI runner for the organization with ID xxx
  $ lionbackup-cli organization api-allowlist set --organization-id xxx --network "198.51.100.0/24=Office" --network "203.0.113.7/32=CI runner" --enforced

  Switch the check off but keep the office network
  $ lionbackup-cli organization api-allowlist set --organization-id xxx --network "198.51.100.0/24=Office" --enforced=false

  Replace the list only if it is still at revision 3
  $ lionbackup-cli organization api-allowlist set --organization-id xxx --network 198.51.100.0/24 --enforced --revision 3
```

### Options

```
      --enforced[=true|false]    Enforce the list: the API then answers only requests from the listed networks. If unset, the current switch is kept; --enforced=false switches the check off
  -h, --help[=true|false]        Help for "lionbackup-cli organization api-allowlist set"
      --network stringArray      Network as CIDR, optionally with a description: "CIDR" or "CIDR=description". Repeat the flag for each network
      --organization-id string   Organization ID
      --revision int             Revision the change is meant for, as "api-allowlist describe" shows it. If unset, the current revision is read first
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

* [lionbackup-cli organization api-allowlist](./lionbackup-cli_organization_api-allowlist.md)	 - Manages the API allowlist of an organization

