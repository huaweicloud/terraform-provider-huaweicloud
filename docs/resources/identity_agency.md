---
subcategory: "Identity and Access Management (IAM)"
layout: "huaweicloud"
page_title: "HuaweiCloud: huaweicloud_identity_agency"
description: |-
  Manages an agency resource within HuaweiCloud.
---

# huaweicloud_identity_agency

Manages an agency resource within HuaweiCloud.

-> **NOTE:** You *must* have admin privileges to use this resource.

## Example Usage

### Delegate another HUAWEI CLOUD account to perform operations on your resources

```hcl
variable "agency_name" {}
variable "domain_name" {}

resource "huaweicloud_identity_agency" "test" {
  name                  = var.agency_name
  description           = "Created by terraform script"
  delegated_domain_name = var.domain_name

  project_role {
    project = "cn-north-1"
    roles   = ["Tenant Administrator"]
  }

  domain_roles        = ["Anti-DDoS Administrator"]

  all_resources_roles = ["Server Administrator"]

  enterprise_project_roles {
    enterprise_project = "test_enterprise_project"
    roles              = ["CCE ReadOnlyAccess"]
  }
}
```

### Delegate to Elastic Cloud Server (ECS)

```hcl
variable "agency_name" {}

resource "huaweicloud_identity_agency" "ecs" {
  name                   = var.agency_name
  delegated_service_name = "op_svc_ecs"
}
```

This example creates the agency without granting resource permissions. Before using it with an ECS instance, grant
only the permissions the workload needs and associate the agency with the instance.
See the [IAM guide for ECS agencies](https://support.huaweicloud.com/intl/en-us/bestpractice-iam/iam_0511.html).

-> **NOTE:** Use the account name documented for the service you are delegating to. For ECS, the
[ECS metadata guide](https://support.huaweicloud.com/intl/en-us/usermanual-ecs/ecs_03_0166.html) documents
`op_svc_ecs`. The
[IAM service support table](https://support.huaweicloud.com/intl/en-us/productdesc-iam/iam_01_0024.html) lists
the services that support cloud service agencies, and the
[IAM cloud service agency guide](https://support.huaweicloud.com/intl/en-us/usermanual-iam/iam_06_0004.html)
explains how to set up delegation.

## Argument Reference

The following arguments are supported:

* `name` - (Required, String, NonUpdatable) Specifies the name of agency.  
  The valid length is limited from `1` to `64`.

* `delegated_domain_name` - (Required, String) Specifies the delegated Huawei Cloud account name for an account agency.
  This argument is required unless `delegated_service_name` is set. Exactly one of the two must be set.

  Both arguments send their value to IAM as `trust_domain_name`.
  See the [IAM CreateAgency API](https://support.huaweicloud.com/intl/en-us/api-iam/iam_12_0003.html).
  On read, the provider stores the returned name in `delegated_service_name` only when it has the `op_svc_` prefix
  followed only by ASCII letters, such as `op_svc_ecs`. Any other name, including one with digits or additional
  underscores, is stored in `delegated_domain_name`. Set the name in the argument that matches this rule, otherwise
  every plan shows a change.

* `description` - (Optional, String) Specifies the description (supplementary information) of the agency.  
  The valid length is limited from `0` to `255`, and excluding these characters: `@#$%^&*<>\`.

* `duration` - (Optional, String) Specifies the validity period of the agency.  
  The valid values are as follows:
  + **FOREVER**,
  + **ONEDAY**
  + A specific days, e.g. **20**.

  Default to **FOREVER**.

* `project_role` - (Optional, List) Specifies the roles assignment for the agency which the projects are used to
  grant.  
  The [project_role](#iam_agency_project_role) structure is documented below.

* `domain_roles` - (Optional, List) Specifies the roles assignment for the agency which the domain are used to grant.

* `all_resources_roles` - (Optional, List) Specifies the roles assignment for the agency which the all resources are
  used to grant.  
  Each assignment includes enterprise projects, region-specific projects, and global services under your account.

* `enterprise_project_roles` - (Optional, List) Specifies the roles assignment for the agency which the enterprise
  projects are used to grant.  
  The [enterprise_project_roles](#iam_agency_enterprise_project_roles) structure is documented below.

* `force_dissociate_v5_policies` - (Optional, Bool) Specifies whether to force dissociate the associated v5 policies
  when deleting the agency.  
  Defaults to **false**.

<a name="iam_agency_project_role"></a>
The `project_role` block supports:

* `project` - (Required, String) Specifies the name of project.

* `roles` - (Required, List) Specifies the list of role names used for assignment in a specified project.

<a name="iam_agency_enterprise_project_roles"></a>
The `enterprise_project_roles` block supports:

* `enterprise_project` - (Required, String) Specifies the name of enterprise project.

* `roles` - (Required, List) Specifies the list of role names used for assignment in a specified enterprise project.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The agency ID.

* `expire_time` - The expiration time of agency.

* `create_time` - The creation time of the agency.

## Timeouts

This resource provides the following timeouts configuration options:

* `update` - Default is 20 minutes.
* `delete` - Default is 20 minutes.

## Import

Agencies can be imported using their `id`, e.g.

```bash
$ terraform import huaweicloud_identity_agency.test <id>
```

Note that the imported state may not be identical to your resource definition, due to `all_resources_roles` and
`enterprise_project_roles` field are missing from the API response. It is generally recommended running `terraform plan`
after importing an agency. You can then decide if changes should be applied to the agency, or the resource definition
should be updated to align with the agency. Also you can ignore changes as below.

```hcl
resource "huaweicloud_identity_agency" "test" {
  ...

  lifecycle {
    ignore_changes = [
      all_resources_roles,
      enterprise_project_roles,
    ]
  }
}
```
