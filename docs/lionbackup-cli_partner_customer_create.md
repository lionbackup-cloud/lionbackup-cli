## lionbackup-cli partner customer create

Creates a customer organization

### Synopsis

Creates an organization for a customer and links it to the partner at once. The owner of the service account becomes the new organization's owner.
The partner holds the organization until its customer takes it over: it is billed through the partner, and the partner accepts the terms of 72IT GmbH for it (--accept-terms). No SEPA mandate is set up.
To hand the organization over, make the customer's person an owner of it; that person confirms the terms and the invoice e-mail address in the portal.
One new organization a minute per owner.

```
lionbackup-cli partner customer create [flags]
```

### Examples

```
  Create the customer organization "Praxis Muster GmbH" for the partner organization with ID xxx
  $ lionbackup-cli partner customer create --organization-id xxx --company-name "Praxis Muster GmbH" --company-street "Hauptstr. 1" --company-zip-code 72072 --company-city Tübingen --ceo-name "Erika Muster" --billing-email rechnung@example.com --accept-terms

  Create an Italian customer organization with a VAT ID
  $ lionbackup-cli partner customer create --organization-id xxx --company-name "Studio Rossi Srl" --company-street "Via Roma 1" --company-zip-code 20121 --company-city Milano --country-code IT --legal-form Srl --vat-id IT12345678901 --ceo-name "Mario Rossi" --billing-email fatture@example.com --accept-terms
```

### Options

```
      --accept-terms[=true|false]   Accept the terms of 72IT GmbH for the organization the partner holds; required
      --billing-email string        E-mail address for invoices (at most 200 characters)
      --billing-mode string         Billing mode; only "partner": the partner is billed until its customer takes the organization over
      --ceo-name string             Name of the managing director (at most 100 characters)
      --company-city string         City (at most 100 characters)
      --company-name string         Company name, also the organization's name (at most 100 characters)
      --company-street string       Street and number (at most 200 characters)
      --company-zip-code string     Postal code (at most 20 characters)
      --country-code string         Country, ISO 3166-1 alpha-2, one of the countries served. If unset, "DE"
  -h, --help[=true|false]           Help for "lionbackup-cli partner customer create"
      --legal-form string           Legal form, one of the country's legal forms (at most 50 characters). If unset, "GmbH"
      --leitweg-id string           Leitweg-ID, for public authorities that receive XRechnung invoices
      --organization-id string      ID of the partner organization
      --vat-id string               VAT ID (at most 30 characters)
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

* [lionbackup-cli partner customer](./lionbackup-cli_partner_customer.md)	 - Manages the partner's customers

