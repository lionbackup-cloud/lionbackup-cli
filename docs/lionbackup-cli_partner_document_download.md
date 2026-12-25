## lionbackup-cli partner document download

Downloads a partner document as PDF

### Synopsis

Downloads a document of the partner program as PDF. KIND is one of: partner_contract, avv_partner, avv_chain, confidentiality, evidence_pack, backup_evidence.
partner_contract (the partner agreement) and avv_partner (the data processing agreement between the partner and lionbackup) are the partner's own; every other kind is about a customer and needs --customer-organization-id. See "lionbackup-cli partner document list".
The PDF is built anew from the current data, and the download is recorded in the audit log of the partner organization and, for a customer document, of the customer's organization.
Without --output, the file is saved in the current directory under the name the API suggests. An existing file is only overwritten with --force.

```
lionbackup-cli partner document download KIND [flags]
```

### Examples

```
  Download the partner agreement of the partner organization with ID xxx
  $ lionbackup-cli partner document download partner_contract --organization-id xxx

  Download the backup evidence of the last 365 days for the customer organization with ID yyy to evidence.pdf
  $ lionbackup-cli partner document download backup_evidence --organization-id xxx --customer-organization-id yyy --days 365 --output evidence.pdf
```

### Options

```
      --customer-organization-id string   ID of the customer organization the document is about; required for every kind but partner_contract and avv_partner
      --days int                          Period a backup_evidence covers, in days: 30, 90 or 365. If unset, 90
      --force[=true|false]                Overwrite an existing file
  -h, --help[=true|false]                 Help for "lionbackup-cli partner document download"
      --organization-id string            ID of the partner organization
      --output string                     Path of the PDF. If unset, the name the API suggests, in the current directory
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

* [lionbackup-cli partner document](./lionbackup-cli_partner_document.md)	 - Lists and downloads partner documents

