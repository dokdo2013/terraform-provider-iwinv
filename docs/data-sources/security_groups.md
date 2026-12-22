---
page_title: "iwinv_security_groups Data Source - iwinv"
subcategory: "Networking"
description: |-
  Read existing iwinv security group attributes.
---

# iwinv_security_groups

[한국어](https://github.com/dokdo2013/terraform-provider-iwinv/blob/main/docs/ko/data-sources/security_groups.md) · [Complete schema reference](../guides/schema_reference.md#iwinv_security_groups-data-source)

Reads all API-visible groups. There are no input arguments or name filters.

## Example Usage

```hcl
data "iwinv_security_groups" "all" {}
```

`ids` is a computed `list(string)` and `groups` is a computed list of objects. Both use lexical ID order; corresponding positions identify the same group. Empty inventories return empty lists.

Read attributes (each `groups` row):

## Argument Reference

This data source has no arguments.

## Attribute Reference

| Attribute | Type | Meaning |
| --- | --- | --- |
| `id` | string | Exact remote identity. |
| `name` | string | Literal API title; names need not be unique. |
| `description` | nullable string | HTML-unescaped exactly once; null and empty remain distinct. |
| `allow_icmp` | bool | Maps the API Y/N ICMP flag. |

## Behavior and limitations

Rules, attached instances and arbitrary response fields are excluded. Reads neither own nor mutate remote objects and do not support import. Use the [security group resource](../resources/security_group.md) to manage attributes.

The list validates counts, page numbers/sizes, fields and unique IDs across all pages before returning. Authentication/HTTP errors and later-page failures never become empty or partial results. Sorting stabilizes response ordering but cannot guarantee an atomic snapshot during concurrent inventory changes. There is no input ID; use [security_group](security_group.md) for an exact-ID detail lookup.

Synthetic Core tests cover 51-row pagination, reordered responses, duplicate names, null/empty descriptions, exact IDs, invalid/missing IDs, permission/late-page errors and unknown references. Live acceptance uses one run-owned fixture to compare list/detail, round-trip descriptions, refresh after an external rename and verify no-change plans, then deletes that fixture. More than 50 live groups, attachments and firewall traffic enforcement remain separate checks.

[Example](https://github.com/dokdo2013/terraform-provider-iwinv/blob/main/examples/data-sources/iwinv_security_groups/main.tf) · [Verification](https://github.com/dokdo2013/terraform-provider-iwinv/blob/main/design/en/contract-progress.md)

Sources: [official list](https://iwinv.readme.io/reference/get_v1-security-groups), [official detail](https://iwinv.readme.io/reference/get_v1-security-groups-id).
