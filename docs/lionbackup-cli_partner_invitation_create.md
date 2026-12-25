## lionbackup-cli partner invitation create

Creates an invitation link

### Synopsis

Creates a one-time invitation code for one account, valid for 14 days.
The owner of the customer organization accepts it in the portal, signed in with the account of --recipient-email; nobody else can accept it.
With --billing-mode partner the partner is invoiced from the month of the acceptance (or the month after, if the customer had already stored data in that month); with "direct" the customer is invoiced by lionbackup.
The code and the link are shown only once, in this answer. lionbackup sends no e-mail: store them right away and pass them on yourself.

```
lionbackup-cli partner invitation create [flags]
```

### Examples

```
  Invite the owner owner@example.com, billing the customer through the partner organization with ID xxx
  $ lionbackup-cli partner invitation create --organization-id xxx --recipient-email owner@example.com --billing-mode partner

  Invite a customer that lionbackup invoices directly, with a note for yourself
  $ lionbackup-cli partner invitation create --organization-id xxx --recipient-email owner@example.com --billing-mode direct --note "Praxis Muster"
```

### Options

```
      --billing-mode string      Who receives the customer's invoices: "partner" (the partner) or "direct" (the customer, from lionbackup)
  -h, --help[=true|false]        Help for "lionbackup-cli partner invitation create"
      --note string              Note for the partner only, such as the customer it is meant for (at most 200 characters)
      --organization-id string   ID of the partner organization
      --recipient-email string   E-mail address of the lionbackup account of the customer organization's owner; only that account can accept the invitation. The account need not exist yet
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

