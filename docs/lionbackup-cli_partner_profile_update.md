## lionbackup-cli partner profile update

Updates the partner profile

### Synopsis

Updates the display name and the contact the partner's customers see, on their organization page and in the lionbackup Wizard.
A flag left out keeps its value. An empty --contact-phone, --contact-email or --contact-url removes the value; the display name cannot be removed.

```
lionbackup-cli partner profile update [flags]
```

### Examples

```
  Set the display name and the support phone number of the partner organization with ID xxx
  $ lionbackup-cli partner profile update --organization-id xxx --display-name "Muster IT" --contact-phone "+49 7071 12345"

  Remove the contact URL
  $ lionbackup-cli partner profile update --organization-id xxx --contact-url ""
```

### Options

```
      --contact-email string     Support e-mail address (at most 254 characters). Empty removes it
      --contact-phone string     Support phone number: digits, spaces and "()/.-", an optional leading "+" (at most 40 characters). Empty removes it
      --contact-url string       Support web page, "https://" only (at most 300 characters). Empty removes it
      --display-name string      Name the customers see (1 to 100 characters)
  -h, --help[=true|false]        Help for "lionbackup-cli partner profile update"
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

* [lionbackup-cli partner profile](./lionbackup-cli_partner_profile.md)	 - Manages the partner profile

