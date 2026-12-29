---
subcategory: "Identity and Access Management (IAM)"
layout: "huaweicloud"
page_title: "HuaweiCloud: huaweicloud_identity_service_agency"
description: |-
  Manages an IAM service agency resource within HuaweiCloud.
---

# huaweicloud_identity_service_agency

Manages an IAM service agency resource within HuaweiCloud.

A service agency is a trust agency (IAM new edition, API version v5) whose trusted principal is a single
HUAWEI CLOUD service. It lets that service act on resources in your account with the identity policies attached to the
agency.

-> **NOTE:** You *must* have admin privileges to use this resource.

-> **NOTE:** Choose the agency resource that matches the IAM permission model you use:
  <br/>1. `huaweicloud_identity_agency` uses the IAM v3 agency APIs (`/v3.0/OS-AGENCY/agencies`) and grants roles
  scoped to projects, the domain or enterprise projects.
  <br/>2. `huaweicloud_identity_service_agency` (this resource) and `huaweicloud_identity_trust_agency` use the IAM v5
  APIs (`/v5/agencies`), attach identity policies by name through `policy_names`, and export a `urn`.
  Use this resource when the trusted principal is one cloud service, and `huaweicloud_identity_trust_agency` when you
  need to write the trust policy yourself, for example to trust an account or a SAML or OIDC identity provider.

## Example Usage

### Delegate API Gateway to access NAT Gateway resources

```hcl
variable "agency_name" {}

resource "huaweicloud_identity_service_agency" "test" {
  name                   = var.agency_name
  delegated_service_name = "service.APIG"
  policy_names           = ["NATReadOnlyPolicy"]
  duration               = 7200
  description            = "Created by terraform script"

  tags = {
    foo = "bar"
  }
}
```

### Attach a custom identity policy

```hcl
variable "agency_name" {}

resource "huaweicloud_identityv5_policy" "test" {
  name            = "cce-read-nat"
  policy_document = jsonencode(
    {
      Version = "5.0"
      Statement = [
        {
          Effect   = "Allow"
          Action   = ["nat:*:get*", "nat:*:list*"]
          Resource = ["*"]
        },
      ]
    }
  )
}

resource "huaweicloud_identity_service_agency" "test" {
  name                   = var.agency_name
  delegated_service_name = "service.CCE"
  policy_names           = [huaweicloud_identityv5_policy.test.name]
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required, String, ForceNew) Specifies the name of service agency. The name is a string of `1` to `64`
  characters. Only English letters, digits, underscores (_), plus (+), equals (=), commas (,), dots (.), ats (@) and
  hyphens (-) are allowed.  
  Changing this will create a new service agency.

* `delegated_service_name` - (Required, String, ForceNew) Specifies the service principal of the cloud service to
  delegate to. The value starts with `service.` and is followed by `1` to `56` letters, digits or hyphens (-),
  such as **service.APIG**, **service.CCE** or **service.ECS**. Use the value exactly as listed, including its case.  
  The service principals are listed in the **Service Principal** column of
  [Cloud Services for Using Identity Policies and Trust Agencies](https://support.huaweicloud.com/intl/en-us/usermanual-iam5/iam_01_1224.html),
  and can also be queried with the [ListServicePrincipalsV5](https://support.huaweicloud.com/intl/en-us/api-iam5/ListServicePrincipalsV5.html)
  API (`GET /v5/service-principals`).  
  Changing this will create a new service agency.

  This format differs from the `delegated_service_name` of `huaweicloud_identity_agency`, which takes an IAM v3 cloud
  service account name such as **op_svc_ecs**.

  The provider builds the trust policy of the agency from this value, as follows:

  ```json
  {
    "Version": "5.0",
    "Statement": [
      {
        "Effect": "Allow",
        "Principal": {"Service": ["service.APIG"]},
        "Action": ["sts:agencies:assume"]
      }
    ]
  }
  ```

  On read, the provider takes the value from the first service principal of the first statement of the trust policy.

* `policy_names` - (Required, List) Specifies the names of one or more identity policies to attach to the service
  agency. Both system-defined identity policies, such as **NATReadOnlyPolicy**, and custom identity policies, such as
  those managed by `huaweicloud_identityv5_policy`, are supported. Role and policy names of the IAM v3 permission model
  cannot be used here.

* `path` - (Optional, String, ForceNew) Specifies the resource path. It is made of several strings, each containing one
  or more English letters, digits, underscores (_), plus (+), equals (=), comma (,), dots (.), at (@) and hyphens (-),
  and must be ended with slash (/). Such as **foo/bar/**. It's a part of the uniform resource name.
  Default is **empty**.  
  Changing this will create a new service agency.

* `duration` - (Optional, Int) Specifies the maximum session duration of the service agency, in seconds.
  It is sent to IAM as `max_session_duration`. The value ranges from `3,600` to `43,200`.
  Default value is `3,600`.

* `tags` - (Optional, Map) Specifies the tags of the service agency.

* `description` - (Optional, String) Specifies the description of the service agency.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The service agency ID.

* `trust_policy` - The trust policy of the service agency. It's a JSON string.

* `urn` - The uniform resource name of the service agency. Format is `iam::$accountID:agency:$path$agencyName` where
  `$accountID` is IAM account ID, `$path` is `path`, `$agencyName` is `name`.

* `created_at` - The time when the service agency was created.

## Timeouts

This resource provides the following timeouts configuration options:

* `create` - Default is 10 minutes.
* `update` - Default is 10 minutes.

## Import

Service agencies can be imported using the `id`, e.g.

```bash
$ terraform import huaweicloud_identity_service_agency.test <id>
```
