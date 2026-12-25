## lionbackup-cli partner document

Lists and downloads partner documents

### Synopsis

Provides functionality for the documents of the partner program: the partner agreement and data processing agreements, and per customer the processing chain, the confidentiality undertaking and the evidence.
Every PDF is built anew from the current data on download, and every download is recorded in the audit log.

```
lionbackup-cli partner document [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli partner document"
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

* [lionbackup-cli partner](./lionbackup-cli_partner.md)	 - Manages a partner organization
* [lionbackup-cli partner document download](./lionbackup-cli_partner_document_download.md)	 - Downloads a partner document as PDF
* [lionbackup-cli partner document list](./lionbackup-cli_partner_document_list.md)	 - Lists the partner documents you may download

