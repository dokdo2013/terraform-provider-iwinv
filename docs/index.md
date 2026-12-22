---
page_title: "iwinv Provider"
description: |-
  Configure the independent community Terraform provider for iwinv.
---

# iwinv Provider

[한국어](https://github.com/dokdo2013/terraform-provider-iwinv/blob/main/docs/ko/index.md)

Manage supported iwinv control-plane resources using Terraform configuration, references, import and drift detection. This is an independent community project, not an official SmileServ/iwinv product. It provides eighteen data sources and seven resources: security groups, ingress/egress rules, webhosting, DBMS, content cache and NAS. **It cannot create compute instances or disks yet.**

## Example Usage

Start with a read-only zone query. It does not provision a server or change your account.

```hcl
terraform {
  required_version = ">= 1.14.0"
  required_providers {
    iwinv = {
      source  = "dokdo2013/iwinv"
      version = "~> 0.1"
    }
  }
}

provider "iwinv" {}

data "iwinv_availability_zones" "available" {}

output "zone_ids" {
  value = data.iwinv_availability_zones.available.zone_ids
}
```

Provide `IWINV_ACCESS_KEY` and `IWINV_SECRET_KEY` through your private environment or secret manager. They are control-plane API credentials, not console login credentials, SSH keys, S3 keys or MCP OAuth tokens. Do not paste real keys into `.tf` files, examples, shell history or issue reports. Keep the key's allowed source IP consistent with the machine running Terraform. The provider uses the fixed HTTPS endpoint `https://api-kr.iwinv.kr`, verifies TLS and does not read CLI profiles or perform interactive login.

Run `terraform init` to install the provider, then `terraform validate` and `terraform plan`. Validation needs no API credentials; reading data during plan does.

## Argument Reference

| Argument | Type | Configuration |
| --- | --- | --- |
| `access_key` | optional, sensitive string | Explicit value takes precedence over `IWINV_ACCESS_KEY`. Omitted/null uses that environment variable. |
| `secret_key` | optional, sensitive string | Explicit value takes precedence over `IWINV_SECRET_KEY`. Omitted/null uses that environment variable. |

Both resolved values must be known, contain a non-whitespace character and contain no line breaks when configuring the provider. The provider passes these values to its client without trimming surrounding spaces. An explicit empty or unknown value is an error, not a fallback to a different account. Each field resolves independently: when using an alias for another account, provide **both** values from the same intended account. Terraform's standard `alias` and `provider = iwinv.alias_name` select a provider configuration; no `region`, endpoint override, `profile` or `default_tags` setting is implemented.

`Sensitive` hides ordinary CLI display; it is not encryption and does not make arbitrary Terraform variables, outputs or saved plans safe to share. Prefer environment injection. Resource password handling and billing-state sensitivity are documented on their individual pages.

## Request timing and recovery

The client spaces request admission by one second **per provider configuration**, including reads and polling. This is a local pacing policy, not a verified account-wide quota. Aliases and separate Terraform processes have independent clients, even when they use the same account. Coordinate concurrent runs; adding aliases does not increase the account's allowed API rate.

Resource `timeouts` bound the whole operation, including request admission, HTTP calls and polling. The defaults are `read = "1m"` and `create`/`update`/`delete = "5m"`. Each HTTP read has its own 30-second limit. A create, update or delete request may use the full operation timeout, because giving up early would lose the ID of a service that iwinv is still creating. Data sources can make many requests and have no `timeouts` block.

While confirming a write, the provider repeats reads after network errors, HTTP 429 and HTTP 5xx until the operation timeout. It never repeats an uncertain write. The [cache resource](resources/content_cache.md) has one exception for a verified "busy" rejection. A timeout or interrupted apply does not roll back a request already accepted by iwinv. Keep the state and inspect the exact resource before applying again; do not clear state or repeat creation simply because a request timed out. If the next plan proposes replacing a service that was just created, follow the failure-recovery steps on that resource's page before applying.

## Find the right data source or resource

| Task | Start here |
| --- | --- |
| Inspect API-visible zones | [availability_zones](data-sources/availability_zones.md) |
| Choose an image by its exact ID | [images](data-sources/images.md), then [image](data-sources/image.md) |
| Choose a compute product by its exact ID | [instance_types](data-sources/instance_types.md), then [instance_type](data-sources/instance_type.md) |
| Reference an existing SSH key | [ssh_keys](data-sources/ssh_keys.md), then [ssh_key](data-sources/ssh_key.md) |
| Manage a security group and independent rules | [security_group](resources/security_group.md), [rule guide](guides/security_group_rules.md) |
| Manage hosted services | [webhosting](resources/webhosting.md), [db_instance](resources/db_instance.md), [content_cache](resources/content_cache.md), [shared_storage](resources/shared_storage.md) |
| Inspect financial summaries | [current_bill](data-sources/current_bill.md), [bills](data-sources/bills.md) |

Data sources read remote information and do not own or import objects. Resources can create, change and delete services and incur charges. Read the resource's import, replacement, secret and deletion constraints before applying; use dedicated test resources and check cleanup against their exact IDs.

Compute instances, attachments, webmail service/mailbox management, service-specific object/message operations and the broader roadmap remain incomplete. Catalog visibility does not prove creation eligibility, available capacity or compatibility. There is no AWS IAM/ARN/tag model hidden behind the AWS-familiar naming. The [capability ledger](https://github.com/dokdo2013/terraform-provider-iwinv/blob/main/design/inventory/implementation.json) and [verification record](https://github.com/dokdo2013/terraform-provider-iwinv/blob/main/design/en/contract-progress.md) distinguish implemented features from proposals and unresolved contracts.

## Troubleshooting

- **Invalid configuration:** check that both intended control-plane credentials are available to the Terraform process and are not explicitly empty or unknown. Do not print them to debug.
- **IP/authentication error:** check the API key's source-IP policy and the caller's system clock. An endpoint-specific denial can remain even when another endpoint works; do not treat it as an empty catalog.
- **No exact match:** choose an ID returned for the intended account, not a display name, converted AWS ID or list position. A failed detail lookup is not an instruction to create a replacement.
- **A plan wants to create services that already exist:** stop and check which account's keys are in use. With another account's keys, iwinv returns a valid list without your services, so Terraform treats them as deleted and removes them from state. Applying then creates duplicates, and the originals keep running and may keep charging. A security group or rule that is still missing right after creation is dropped the same way. Restore the correct keys, then recover the previous state from your backend or import each service by ID.
- **Contract/metadata error:** preserve a private diagnostic and report a sanitized summary. A malformed response or later-page error is intentionally not accepted as a partial list.

Official service documentation: [iwinv developer guide](https://docs.iwinv.kr/developers/cli/commands/account). Community bugs: [GitHub issues](https://github.com/dokdo2013/terraform-provider-iwinv/issues). Exclude keys, state, saved plans, raw account responses and financial data from reports.

See the [schema reference](guides/schema_reference.md) for all attributes, nested structures, input flags and secret flags.
