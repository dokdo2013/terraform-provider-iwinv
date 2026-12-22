---
page_title: "iwinv_db_instance Resource - iwinv"
subcategory: "Database"
description: |-
  Manages a cloud DBMS service and its authoritative IPv4 allowlist.
---

# iwinv_db_instance (Resource)

[한국어](https://github.com/dokdo2013/terraform-provider-iwinv/blob/main/docs/ko/resources/db_instance.md) · [Provider setup](../index.md) · [Complete schema reference](../guides/schema_reference.md#iwinv_db_instance-resource)

Live tests covered an available STD Redis product.
It manages service creation/deletion and the complete allowed-IP set. It does not manage database content, users/passwords,
backups, replication, DNS, SQL/Redis queries, engine upgrades or data migration. Other engines and products use the same API but have not been tested live.

## Example Usage

Use the [complete example](https://github.com/dokdo2013/terraform-provider-iwinv/blob/main/examples/resources/iwinv_db_instance/main.tf) with a reviewed product ID, fresh account name
and your intended nonempty IPv4 host set. The example enables `prevent_destroy` because service deletion is irreversible.
Removing the resource block also removes this guard; console/API deletion remains possible. [Scope](https://developer.hashicorp.com/terraform/language/meta-arguments/lifecycle#prevent_destroy).

```hcl
variable "product_id" { type = string }
variable "account_name" { type = string }
variable "allowed_ips" { type = set(string) }

resource "iwinv_db_instance" "example" {
  product_id   = var.product_id
  account_name = var.account_name
  name         = "tf-example-dbms"
  allowed_ips  = var.allowed_ips

  lifecycle { prevent_destroy = true }
}
```

`allowed_ips` owns the **entire** allowlist, despite the API operation being named “add”. An update replaces the previous list;
external changes are drift and Terraform restores the configured set. Order does not cause differences. One resource owns all members;
do not manage the same list through a second resource or another state.

An empty PUT was rejected by the live API and retained its previous value. The provider therefore requires at least one canonical IPv4
host and rejects empty sets, CIDRs, IPv6 and null members before writes. Removing the final address is not supported. Destroy deletes
the DBMS service itself; it is not an allowlist-clear operation. A pre-existing observed empty list is readable, but a managed configuration
must supply a supported nonempty set. IP control-plane read-back is not a proof of packet filtering or successful database access.

## Argument Reference

| Argument | Type | Behavior |
| --- | --- | --- |
| `product_id` | required string | Exact nonempty creation ID. Changing it replaces the service. |
| `name` | required string | Alias, 4–32 Unicode code points. Replacement on change. |
| `account_name` | optional string | Initial 6–12 ASCII-letter account. Required to create. The API never returns it, so import leaves it empty. Adding it after import only records it in state. Changing or removing it replaces the service. |
| `description` | optional + computed string | Default empty, maximum 50 code points. Empty is omitted on create. Changes replace. |
| `allowed_ips` | required set(string) | Nonempty authoritative IPv4 host set. Changes update in place. |

## Attribute Reference

| Attribute | Type | Behavior |
| --- | --- | --- |
| `id` | computed string | Exact positive decimal `service_idx`, without float64 rounding. |
| `status` | computed string | Observed control-plane state. `active` does not prove connectivity. |
| `product_type` | computed string | Observed `spec.type` tier, not an engine name. |
| `engine_version` | computed string | Observed `spec.ver`; not a configurable version or upgrade selector. |
| `address` | computed string | Default domain, without an inferred port or protocol. |
| `domains` | computed map(string) | All observed label-to-domain mappings. |

## Timeouts and ownership

Local `timeouts` defaults: create/update/delete `5m`, read `1m`; all configured durations must be positive.
Changing only timeouts does not write to the service. Names/descriptions are literal; no HTML decoding or normalization occurs.

The catalog has duplicate product IDs across versions and even available rows with an empty creation ID. The create API accepts
only `product_id`, not a version selector. Do not select an empty ID, deduplicate away version rows or assume a catalog version will be
provisioned. Inspect the observed version after creation. CPU/price/storage unit fields are excluded until verified.
Use the read-only [product catalog](../data-sources/db_instance_products.md) to review complete rows and ambiguity.

## Replacement

Only the allowlist has a verified update endpoint. Changes to name, product, description or a recorded account name replace the entire service
and destroy its data. Ordinary replacements require a known different account name. An imported service has no account name in state, so the provider refuses to
replace it until you first apply the original `account_name` on its own. Use backups and a planned migration.
`create_before_destroy` can provision a new account first; it does not transfer data or clients for you.

Explicit `-replace`, taint and external deletion are separate Terraform Core behaviors and can bypass ordinary attribute comparisons.
Choose a fresh account for recreation. Account-name reuse rules after DBMS deletion are unverified; the hosting service's 24-hour rule
is **not** assumed to apply here. Plan-only tests inspect explicit replacement without executing same-name recreation.

## Import

Import by exact service ID after matching all readable settings:

```sh
terraform import iwinv_db_instance.example 123456789
terraform plan
```

The ID above is a synthetic placeholder. Omit `account_name` if its creation history is unavailable; it is never guessed from the domain.
Read restores product, name, description, allowed IPs, status, tier/version and domains. Initial account history and local timeouts are not
imported. Adding an account name later keeps the service and only records the name in state; the provider cannot check that it is the original name. Never concurrently own
one service from two states. Use configuration matching the imported allowlist and description to obtain a no-change plan.

## Failure recovery

### Terraform wants to replace a service it just created

If creation succeeded but the provider could not confirm it, for example because the API was unavailable until the timeout ended, Terraform
marks the resource as **tainted**. The next plan then proposes destroying and recreating it. Do not apply that plan yet:

1. Find the service in the iwinv console by the ID in the error or in `terraform state show`.
2. If it is healthy and matches your configuration, run `terraform untaint iwinv_db_instance.example`, then `terraform plan`.
3. Replace it only if the service is really broken and its data is not needed.

Brief read failures (network errors, HTTP 429 and 5xx) are retried until the operation timeout. Writes are not.
If creation failed **without** an ID, the service may still exist outside Terraform. Look for its name in the console before applying again,
then import or delete it.

### How the provider confirms changes

Create sends one request, saves a returned unambiguous ID before validating remaining receipt fields, and waits for active Read with
matching managed settings. The create receipt's domain is a string; Read's domain is an object. They use separate decoders.
Unverified receipts and delayed visibility preserve identity. A never-verified creation missing from the list produces a Read error;
its ID is retained, and deletion addresses the known identity once. A previously active service's confirmed absence can remove state.

Update errors, mismatched acknowledgements and convergence timeouts preserve prior state. Refresh before deciding another write;
the remote outcome may differ. API errors, HTTP 404, partial lists, duplicates and changed pagination metadata never establish absence.
Writes are not automatically replayed. Delete acknowledgement plus exact-ID absence is required; it does not independently prove billing termination.

See the [lifecycle decisions](https://github.com/dokdo2013/terraform-provider-iwinv/blob/main/design/en/dbms-lifecycle.md) and [verification evidence](https://github.com/dokdo2013/terraform-provider-iwinv/blob/main/design/en/contract-progress.md).

Sources: [create](https://iwinv-dbms.readme.io/reference/클라우드-dbms-생성),
[allowlist](https://iwinv-dbms.readme.io/reference/접근-허용-ip-추가),
[delete](https://iwinv-dbms.readme.io/reference/클라우드-dbms-삭제),
[products](https://iwinv-dbms.readme.io/reference/클라우드-dbms-상품-조회).
