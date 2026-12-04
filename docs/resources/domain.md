---
page_title: "openprovider_domain Resource - terraform-provider-openprovider"
subcategory: ""
description: |-
  Manages an OpenProvider domain. Supports both domain registration and domain transfer.
---

# openprovider_domain (Resource)

Manages an OpenProvider domain. Supports both domain registration and domain transfer. To transfer a domain, provide an auth_code.

## Example Usage

### Domain Registration

#### Basic

```terraform
resource "openprovider_domain" "example" {
  name         = "example.com"
  owner_handle = "owner123"
  period       = 1
}
```

#### With Customer Handle

```terraform
# Create a customer for the domain owner
resource "openprovider_customer" "domain_owner" {
  email = "owner@example.com"

  phone {
    country_code = "1"
    area_code    = "555"
    number       = "1234567"
  }

  address {
    street  = "Main Street"
    number  = "100"
    city    = "New York"
    state   = "NY"
    zipcode = "10001"
    country = "US"
  }

  name {
    first_name = "John"
    last_name  = "Doe"
  }
}

# Register a domain using the customer handle
resource "openprovider_domain" "example" {
  domain       = "example.com"
  owner_handle = openprovider_customer.domain_owner.handle
  period       = 1
}
```

#### With NS Group (Recommended)

```terraform
resource "openprovider_nsgroup" "my_nameservers" {
  name = "cloudflare-ns"

  nameservers {
    name = "ns1.cloudflare.com"
  }

  nameservers {
    name = "ns2.cloudflare.com"
  }
}

resource "openprovider_domain" "example" {
  domain       = "example.com"
  owner_handle = "owner123"
  period       = 1
  ns_group     = openprovider_nsgroup.my_nameservers.name
}
```

#### With DS Records (DNSSEC)

```terraform
resource "openprovider_domain" "dnssec" {
  domain       = "mydomain.com"
  owner_handle = "owner123"
  period       = 1
  autorenew    = true

  # Optional DS records for DNSSEC
  ds_records = [
    {
      algorithm  = 8
      flags      = 257
      protocol   = 3
      public_key = "AwEAAaz/tAm8yTn4Mfeh5eyI96WSVexTBAvkMgJzkKTOiW1vkIbzxeF3+/4RgWOq7HrxRixHlFlExOLAJr5emLvN7SWXgnLh4+B5xQlNVz8Og8kvArMtNROxVQuCaSnIDdD5LKyWbRd2n9WGe2R8PzgCmr3EgVLrjyBxWezF0jLHwVN8efS3rCj/EWgvIWgb9tarpVUDK/b58Da+sqqls3eNbuv7pr+eoZG+SrDK6nWeL3c6H5Apxz7LjVc1uTIdsIXxuOLYA4/ilBmSVIzuDWfdRUfhHdY6+cn8HFRm+2hM8AnXGXws9555KrUB5qihylGa8subX2Nn6UwNR1AkUTV74bU="
    }
  ]
}
```

#### Full (Legacy Nameservers)

```terraform
resource "openprovider_domain" "prod" {
  name           = "mydomain.com"
  owner_handle   = "owner123"
  admin_handle   = "admin456"
  tech_handle    = "tech789"
  billing_handle = "bill001"
  period         = 2
  autorenew      = true
}
```

### Domain Transfer

To transfer a domain, provide an `auth_code` obtained from your current registrar.

#### Basic Transfer

```terraform
# Transfer a domain to OpenProvider with auth code
variable "auth_code" {
  type        = string
  sensitive   = true
  description = "The authorization code from your current registrar"
}

resource "openprovider_customer" "owner" {
  email = "owner@example.com"
  phone = {
    country_code = "1"
    area_code    = "555"
    number       = "1234567"
  }
  address = {
    street  = "Main St"
    number  = "123"
    city    = "New York"
    country = "US"
    zipcode = "10001"
  }
  name = {
    first_name = "John"
    last_name  = "Doe"
  }
}

resource "openprovider_domain" "transferred" {
  domain       = "example.com"
  auth_code    = var.auth_code
  owner_handle = openprovider_customer.owner.handle
  autorenew    = true
}
```

#### Transfer with a Write-only Auth Code

```terraform
# Transfer a domain with an auth code that stays out of the plan and the state.
# Write-only arguments need Terraform 1.11 or OpenTofu 1.11, or later.
variable "auth_code" {
  type        = string
  sensitive   = true
  ephemeral   = true
  description = "The authorization code from your current registrar"
}

resource "openprovider_domain" "transferred" {
  domain       = "example.com"
  auth_code_wo = var.auth_code
  # Increase this to send the transfer again with a new code.
  auth_code_wo_version = 1
  owner_handle         = "XX123456-XX"
  autorenew            = true
}
```

#### Transfer with Import Options

```terraform
# Transfer a domain with multiple contact handles
variable "auth_code" {
  type        = string
  sensitive   = true
  description = "The authorization code from your current registrar"
}

resource "openprovider_customer" "owner" {
  email = "owner@example.com"
  phone = {
    country_code = "1"
    area_code    = "555"
    number       = "1234567"
  }
  address = {
    street  = "Main St"
    number  = "123"
    city    = "New York"
    country = "US"
    zipcode = "10001"
  }
  name = {
    first_name = "John"
    last_name  = "Doe"
  }
}

resource "openprovider_customer" "admin" {
  email = "admin@example.com"
  phone = {
    country_code = "1"
    area_code    = "555"
    number       = "7654321"
  }
  address = {
    street  = "Main St"
    number  = "123"
    city    = "New York"
    country = "US"
    zipcode = "10001"
  }
  name = {
    first_name = "Jane"
    last_name  = "Smith"
  }
}

resource "openprovider_domain" "transferred" {
  domain         = "example.com"
  auth_code      = var.auth_code
  owner_handle   = openprovider_customer.owner.handle
  admin_handle   = openprovider_customer.admin.handle
  tech_handle    = openprovider_customer.admin.handle
  billing_handle = openprovider_customer.admin.handle
  autorenew      = true
}
```

#### Transfer with NS Group

```terraform
# Transfer a domain with a specific nameserver group
variable "auth_code" {
  type        = string
  sensitive   = true
  description = "The authorization code from your current registrar"
}

resource "openprovider_customer" "owner" {
  email = "owner@example.com"
  phone = {
    country_code = "1"
    area_code    = "555"
    number       = "1234567"
  }
  address = {
    street  = "Main St"
    number  = "123"
    city    = "New York"
    country = "US"
    zipcode = "10001"
  }
  name = {
    first_name = "John"
    last_name  = "Doe"
  }
}

resource "openprovider_nsgroup" "dns" {
  name = "my-dns-servers"
  nameservers = [
    { name = "ns1.example.com" },
    { name = "ns2.example.com" },
  ]
}

resource "openprovider_domain" "transferred" {
  domain       = "example.com"
  auth_code    = var.auth_code
  owner_handle = openprovider_customer.owner.handle
  ns_group     = openprovider_nsgroup.dns.name
  autorenew    = true
}
```

## Important Notes

- **Transfer vs Registration**: The resource automatically detects whether to register or transfer based on the presence of `auth_code`. If `auth_code` is provided, a transfer is initiated; otherwise, a new domain is registered.
- **Transfer Process**: Domain transfers typically take 5-7 days to complete. The resource is created once the transfer is initiated (status: `REQ`), not when it completes (status: `ACT`). A transfer sends `dnssec_keys` and `is_dnssec_enabled` with the transfer request. With `dnssec_keys = []`, the transfer sends an empty list, so that the domain does not keep the keys of the registrar it comes from. While the status is `REQ` or `PEN`, the state keeps the DNSSEC values of the configuration. When the transfer completes, a refresh reads the DNSSEC values from OpenProvider again, and a difference from the configuration plans an update that sends the keys.
- **Auth Code**: The authorization code (EPP code) must be obtained from your current registrar before initiating the transfer. This field is sensitive and should be stored securely.
- **Delete Behavior**: `on_destroy` says what a destroy does to the domain at OpenProvider. `retain` (the default) removes it from Terraform state only; the domain remains at OpenProvider, and an `import` takes it back. `expire` also removes it from Terraform state, and turns its autorenew off at OpenProvider, so the domain expires at its expiration date at OpenProvider. For some extensions, that date is some days before the expiration date at the registry. `delete` deletes the domain at OpenProvider, which is irreversible past its soft quarantine. When the account shows the domain as deleted (status `DEL`), for example after a transfer to a different registrar, a destroy makes no change at OpenProvider and gives a warning. A refresh removes such a domain from Terraform state. A destroy uses the value in state, not the value in the configuration: apply a change of `on_destroy` before a destroy. Use `lifecycle { prevent_destroy = true }` to refuse a destroy altogether.

<!-- schema generated by tfplugindocs -->
## Schema

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `domain` (String) The domain name (e.g., example.com).
- `owner_handle` (String) The owner contact handle for the domain. A change of this handle changes the owner of the domain at the registrar. The provider does not accept a fee for the change: when the registry requires a fee or a trade, the registrar refuses the update and the apply fails.

### Optional

> **NOTE**: [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.

- `additional_data` (Map of String) Extension-specific data that the registration or the transfer sends as `additional_data`, for example `{ dk_acceptance = "1" }` for the acceptance of the terms of the `.dk` registry. Keys and values go to OpenProvider as given. Only the order sends it: a change after the registration or the transfer makes no change at OpenProvider and gives a warning, and the provider does not read it back.
- `admin_handle` (String) The admin contact handle for the domain.
- `auth_code` (String, Sensitive) The EPP/Authorization code for domain transfer (also known as transfer code or auth code). This is obtained from the current registrar. When provided, the domain will be transferred instead of registered.
- `auth_code_wo` (String, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) The auth code for a domain transfer, as a write-only argument. Terraform does not keep the value in the plan or in the state, and it can come from an ephemeral value. The provider uses it only when it creates the domain. To transfer again with a new code, change `auth_code_wo_version`. Conflicts with `auth_code`.
- `auth_code_wo_version` (Number) A version of `auth_code_wo`. A change of the version replaces the domain, so the provider sends the transfer again with the code that `auth_code_wo` has then.
- `autorenew` (Boolean) Whether the domain should auto-renew.
- `billing_handle` (String) The billing contact handle for the domain.
- `comments` (String) Comments on the domain, for your own use. An empty string removes them. If you do not set it, the provider keeps the comments that the domain has.
- `currency` (String) The currency `max_cost` is stated in. Defaults to EUR. A quote that comes back in another currency fails the apply rather than being converted, because a wrong conversion would spend money.
- `dnssec_keys` (Attributes List) DNSSEC keys for the domain. Optional. An empty list removes the keys of the domain; when unset, the domain keeps the keys it has. A transfer sends the keys with the transfer request; while the transfer is in progress (status `REQ` or `PEN`), the state keeps the configured keys. (see [below for nested schema](#nestedatt--dnssec_keys))
- `is_dnssec_enabled` (Boolean) Enable DNSSEC for the domain.
- `is_locked` (Boolean) Whether the domain is locked against a transfer to a different registrar. Set it to `false` before you transfer the domain out, and get the authorization code from OpenProvider. If you do not set it, the provider keeps the value that OpenProvider has. Not all extensions have a lock: for such an extension, do not set `is_locked`.
- `is_private_whois_enabled` (Boolean) Whether the owner data of the domain is hidden in the WHOIS (WHOIS privacy). If you do not set it, the provider keeps the value that OpenProvider has. Not every extension allows it: see `is_private_whois_allowed`.
- `max_cost` (Number) The most, in minor units of `currency` (cents for EUR and USD), that this registration or transfer may cost. The live quote is read before anything is ordered, and the apply fails without spending if the quote is higher. No bound is held when this is unset.
- `nameservers` (Attributes List) A list of nameservers of your own, in order, instead of a nameserver group. Use either this or `ns_group`. If you do not set it, the provider does not manage the nameservers, and removing the list from the configuration changes nothing at OpenProvider. (see [below for nested schema](#nestedatt--nameservers))
- `ns_group` (String) The nameserver group to use for this domain. Use this instead of nameserver blocks. If you do not set it, the provider keeps the group that the domain has, and removing it from the configuration changes nothing at OpenProvider. An empty string removes the group.
- `on_destroy` (String) What destroying this resource does to the domain at OpenProvider. `retain` (the default) only forgets the domain in state: it stays in the account, and a later `import` takes it back. `expire` also forgets the domain in state, and turns its autorenew off at OpenProvider: the domain stays in the account until its expiration date at OpenProvider, and then expires. For some extensions, that date is some days before the expiration date at the registry. `delete` deletes the domain at OpenProvider through `DELETE /v1/domains/{id}`; where the registry allows it the domain then goes into OpenProvider's soft quarantine, from where a restore is priced separately. When the account shows the domain as deleted (status `DEL`), for example after a transfer to a different registrar, a destroy makes no change at OpenProvider and gives a warning. A destroy uses the value in state, not the value in the configuration: apply a change of `on_destroy` before a destroy. Use `lifecycle { prevent_destroy = true }` to refuse a destroy altogether.
- `period` (Number) Registration period in years, at least 1. Defaults to 1 when not set. Only applicable for domain registration (not transfers).
- `tech_handle` (String) The tech contact handle for the domain.

### Read-Only

- `cost` (Number) What the operation was quoted at, in minor units of `currency`, at the time it ran.
- `expiration_date` (String) The domain expiration date.
- `id` (String) The domain identifier (domain name).
- `is_private_whois_allowed` (Boolean) Whether OpenProvider allows WHOIS privacy for this domain.
- `status` (String) The current status of the domain. Common values: REQ (transfer requested), ACT (active/completed).

<a id="nestedatt--dnssec_keys"></a>
### Nested Schema for `dnssec_keys`

Required:

- `algorithm` (Number) The algorithm number.
- `flags` (Number) The flags field (typically 257 for KSK or 256 for ZSK).
- `protocol` (Number) The protocol field (typically 3 for DNSSEC).
- `public_key` (String) The public key.


<a id="nestedatt--nameservers"></a>
### Nested Schema for `nameservers`

Required:

- `name` (String) The host name of the nameserver.

Optional:

- `ip` (String) The IPv4 address, for a nameserver below the domain itself.
- `ip6` (String) The IPv6 address, for a nameserver below the domain itself.




## Import

Import a domain using the domain name.

```shell
$ terraform import openprovider_domain.example example.com
```

**Note for Transferred Domains**: If the domain was transferred to OpenProvider, you must provide the `auth_code` in your Terraform configuration after import, or the resource will show a diff on the next plan.
