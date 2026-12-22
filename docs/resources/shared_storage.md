---
page_title: "iwinv_shared_storage Resource - iwinv"
subcategory: "Storage"
description: |-
  Manages an API NAS service and its authoritative IPv4 permission map.
---

# iwinv_shared_storage (Resource)

[한국어](https://github.com/dokdo2013/terraform-provider-iwinv/blob/main/docs/ko/resources/shared_storage.md) · [Provider setup](../index.md) · [Complete schema reference](../guides/schema_reference.md#iwinv_shared_storage-resource)

Manages the configuration of one API NAS service;
it does not mount storage, access files, execute mount information, manage tenant credentials or migrate data.

## Example Usage

Review the available product and use a fresh share name. The [complete example](https://github.com/dokdo2013/terraform-provider-iwinv/blob/main/examples/resources/iwinv_shared_storage/main.tf)
uses documentation-only IPs; replace them with reviewed client IPv4 addresses.

```hcl
variable "product_id" { type = string }
variable "share_name" { type = string }

resource "iwinv_shared_storage" "example" {
  product_id  = var.product_id
  share_name  = var.share_name
  name        = "tf-example-storage"
  description = "Shared application files"
  size_gb     = 100
  allowed_ips = {
    "192.0.2.10" = "RW"
    "192.0.2.11" = "RO"
  }

  lifecycle { prevent_destroy = true }
}
```

## Argument Reference

| Argument | Type | Behavior |
| --- | --- | --- |
| `product_id` | required string | Exact nonempty creation ID; changes replace. Catalog visibility does not guarantee eligibility. |
| `share_name` | optional string | Initial 6–20 ASCII letters/digits; required to create. The API never returns it, so import leaves it empty. Adding it after import only records it in state. Changing or removing it replaces the storage. |
| `name` | required string | Literal alias, 4–32 Unicode code points; changes replace. |
| `description` | optional + computed string | Default empty, maximum 50 code points. Blank omitted on create; changes replace. |
| `size_gb` | required int64 | Documented 100–2000 GB range; changes replace the entire service, not resize. |
| `allowed_ips` | required map(string) | Complete nonempty map of canonical IPv4 hosts to exact `RO` or `RW`; updates in place. |

## Attribute Reference

| Attribute | Type | Behavior |
| --- | --- | --- |
| `id` | computed string | Exact positive decimal `service_idx`; import ID. |
| `status` | computed string | Observed control-plane status. Active does not prove file access or permission enforcement. |
| `address` | computed string | Observed domain; no inferred scheme, port or DNS ownership. |
| `mount_info` | computed string | Opaque observed text; never executed or used to reconstruct share-name history. |

## Timeouts and ownership

Local `timeouts` default to create/update/delete `5m`, read `1m`; durations must be positive.
Timeout-only updates make no remote write. Names and descriptions preserve literal Korean and HTML-looking text.

One resource owns the **entire permission map**. A PUT removes omitted hosts and changes retained-host permissions.
Do not split individual memberships across resources/states. Empty maps, CIDR, IPv6, null permissions and alternate role spellings
are rejected. External changes are drift; Terraform restores configured permissions. Read-back verifies API configuration, not NFS behavior.

Review exact IDs and documented capacity bounds with the [read-only product catalog](../data-sources/shared_storage_products.md).

## Replacement

Only permissions update in place. Product, recorded share name, name, description and capacity changes replace and delete storage.
Replacement requires a known fresh share name. For an imported service, first apply the original `share_name` on its own; until then the provider refuses to replace it. NAS share-name reuse rules remain unverified; no hosting/cache reuse interval is assumed.
`create_before_destroy` can establish the new share first, but **does not copy data or reconfigure clients**.
The example's `prevent_destroy` blocks destruction until explicitly removed. Back up and plan migration before replacement.
Removing the resource block also removes this guard; console/API deletion remains possible. [Scope](https://developer.hashicorp.com/terraform/language/meta-arguments/lifecycle#prevent_destroy).
Explicit taint/`-replace` can bypass ordinary attribute comparisons; supply a fresh name before applying these paths.

## Import

```sh
terraform import iwinv_shared_storage.example 123456789
terraform plan
```

The ID is synthetic. Match the actual product, name, description, size and permission map; omit `share_name` because Read cannot recover it.
Import restores all readable attributes and allows a no-change plan and permission updates without creation history.
Adding `share_name` later keeps the service and only records the name in state. The provider cannot check that it is the original name. One service must belong to one Terraform state.

## Failure recovery

### Terraform wants to replace a service it just created

If creation succeeded but the provider could not confirm it, for example because the API was unavailable until the timeout ended, Terraform
marks the resource as **tainted**. The next plan then proposes destroying and recreating it. Do not apply that plan yet:

1. Find the service in the iwinv console by the ID in the error or in `terraform state show`.
2. If it is healthy and matches your configuration, run `terraform untaint iwinv_shared_storage.example`, then `terraform plan`.
3. Replace it only if the service is really broken and its data is not needed.

Brief read failures (network errors, HTTP 429 and 5xx) are retried until the operation timeout. Writes are not.
If creation failed **without** an ID, the service may still exist outside Terraform. Look for its name in the console before applying again,
then import or delete it.

### How the provider confirms changes

Create sends one POST, stores its exact returned ID before checking the remaining receipt, then waits for active status and matching
readable settings. Failed or delayed initialization retains the ID. A never-verified missing service produces a Read diagnostic;
a previously active service can leave state after validated exact-ID absence. Malformed lists, duplicate IDs and HTTP errors never mean absence.

Before updating permissions, the provider reads the exact parent and checks that its readable settings still match prior state.
Concurrent changes, missing parents or failed reads stop the write. Failed updates retain prior state for reconciliation.
Delete requires a successful acknowledgement and validated absence. No NAS write is automatically retried, including busy or transport errors.
Refresh and reconcile an uncertain outcome before another write; inspect retained failed-create state before Core replacement.
API cleanup does not independently establish billing termination.

See [lifecycle decisions](https://github.com/dokdo2013/terraform-provider-iwinv/blob/main/design/en/nas-lifecycle.md) and [verification evidence](https://github.com/dokdo2013/terraform-provider-iwinv/blob/main/design/en/contract-progress.md).
Sources: [create](https://iwinv-api-nas.readme.io/reference/공유-스토리지-생성),
[permissions](https://iwinv-api-nas.readme.io/reference/접근-허용-ip-추가),
[delete](https://iwinv-api-nas.readme.io/reference/공유-스토리지-삭제).
