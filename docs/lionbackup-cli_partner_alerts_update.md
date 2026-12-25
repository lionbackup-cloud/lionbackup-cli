## lionbackup-cli partner alerts update

Updates where the partner's alerts go

### Synopsis

Updates the alert mail addresses and the webhook. A target whose flags are left out keeps its value.
--email replaces the whole list of addresses (at most ten); repeat it for several. --clear-emails removes all addresses, an empty --webhook-url removes the webhook.
The webhook must be an "https://" URL on a host with public addresses only. A new webhook URL, or a webhook without a secret, gets a new secret; --rotate-secret replaces the secret of the webhook.
The secret is shown only once, in this answer: store it right away. Every alert POST carries the header X-Lionbackup-Signature: sha256=<HMAC-SHA256 of the raw body with the secret>.

```
lionbackup-cli partner alerts update [flags]
```

### Examples

```
  Send the alerts of the partner organization with ID xxx to two addresses
  $ lionbackup-cli partner alerts update --organization-id xxx --email it@example.com --email oncall@example.com

  Set a webhook, keeping the addresses
  $ lionbackup-cli partner alerts update --organization-id xxx --webhook-url https://hooks.example.com/lionbackup

  Replace the webhook secret
  $ lionbackup-cli partner alerts update --organization-id xxx --rotate-secret

  Remove all addresses and the webhook
  $ lionbackup-cli partner alerts update --organization-id xxx --clear-emails --webhook-url ""
```

### Options

```
      --clear-emails[=true|false]    Remove all alert mail addresses
      --email stringArray            Mail address for alerts; repeat it for several (at most ten). Replaces the whole list
  -h, --help[=true|false]            Help for "lionbackup-cli partner alerts update"
      --organization-id string       ID of the partner organization
      --rotate-secret[=true|false]   Replace the secret of the webhook; the new one is shown once
      --webhook-url string           Webhook for alerts, "https://" only (at most 500 characters). Empty removes the webhook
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

* [lionbackup-cli partner alerts](./lionbackup-cli_partner_alerts.md)	 - Manages where the partner's alerts go

