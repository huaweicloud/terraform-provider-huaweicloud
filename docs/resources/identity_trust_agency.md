---
subcategory: "Identity and Access Management (IAM)"
layout: "huaweicloud"
page_title: "HuaweiCloud: huaweicloud_identity_trust_agency"
description: |-
  Manages an IAM trust agency resource within HuaweiCloud.
---

# huaweicloud_identity_trust_agency

Manages an IAM trust agency resource within HuaweiCloud.

A trust agency (IAM new edition, API version v5) is defined by a trust policy, which specifies who can assume the
agency, and by the identity policies attached to it, which specify what the agency can do.

-> **NOTE:** You *must* have admin privileges to use this resource.

-> **NOTE:** Choose the agency resource that matches the IAM permission model you use:
  <br/>1. `huaweicloud_identity_agency` uses the IAM v3 agency APIs (`/v3.0/OS-AGENCY/agencies`) and grants roles
  scoped to projects, the domain or enterprise projects.
  <br/>2. `huaweicloud_identity_trust_agency` (this resource) and `huaweicloud_identity_service_agency` use the IAM v5
  APIs (`/v5/agencies`), attach identity policies by name through `policy_names`, and export a `urn`.
  Use this resource when you need to write the trust policy yourself, for example to trust another account or a SAML
  or OIDC identity provider. To trust a single cloud service, `huaweicloud_identity_service_agency` builds the trust
  policy for you.

## Example Usage

### Delegate a cloud service

```hcl
variable "agency_name" {}

resource "huaweicloud_identity_trust_agency" "test" {
  name                 = var.agency_name
  policy_names         = ["NATReadOnlyPolicy"]
  max_session_duration = 7200
  description          = "Created by terraform script"
  trust_policy         = jsonencode(
    {
      Version = "5.0"
      Statement = [
        {
          Effect = "Allow"
          Action = ["sts:agencies:assume"]
          Principal = {
            Service = ["service.APIG"]
          }
        },
      ]
    }
  )
}
```

### Delegate another account

```hcl
variable "agency_name" {}
variable "trusted_account_id" {}

resource "huaweicloud_identity_trust_agency" "test" {
  name         = var.agency_name
  policy_names = ["NATReadOnlyPolicy"]
  trust_policy = jsonencode(
    {
      Version = "5.0"
      Statement = [
        {
          Effect = "Allow"
          Action = ["sts:agencies:assume"]
          Principal = {
            IAM = [var.trusted_account_id]
          }
        },
      ]
    }
  )
}
```

### Trust a federated OIDC identity provider

The following example lets GitHub Actions workflows that run on the `main` branch of one repository assume the trust
agency. Obtain temporary credentials for it with the `huaweicloud_identityv5_oidc_credential` data source or the
[AssumeAgencyWithOIDC](https://support.huaweicloud.com/intl/en-us/api-iam5/AssumeAgencyWithOIDC.html) API.

```hcl
variable "agency_name" {}
variable "github_org" {}
variable "github_repo" {}

resource "huaweicloud_identityv5_oidc_provider" "github" {
  name       = "github-actions"
  url        = "https://token.actions.githubusercontent.com"
  client_ids = ["https://github.com/${var.github_org}"]
}

resource "huaweicloud_identity_trust_agency" "github" {
  name         = var.agency_name
  policy_names = ["NATReadOnlyPolicy"]
  trust_policy = jsonencode(
    {
      Version = "5.0"
      Statement = [
        {
          Effect = "Allow"
          Action = ["sts:agencies:assumeWithOIDC"]
          Principal = {
            Federated = [huaweicloud_identityv5_oidc_provider.github.urn]
          }
          Condition = {
            StringEquals = {
              "oidc:iss" = ["https://token.actions.githubusercontent.com"]
              "oidc:aud" = ["https://github.com/${var.github_org}"]
              "oidc:sub" = ["repo:${var.github_org}/${var.github_repo}:ref:refs/heads/main"]
            }
          }
        },
      ]
    }
  )
}
```

### Trust a federated SAML identity provider

The `saml:aud` condition must match the login URL of the identity provider, which is the `Recipient` attribute of the
SAML assertion.

```hcl
variable "agency_name" {}
variable "saml_login_url" {}

resource "huaweicloud_identityv5_saml_provider" "test" {
  name                   = "saml-demo"
  saml_metadata_document = file("./idp-metadata.xml")
}

resource "huaweicloud_identity_trust_agency" "test" {
  name         = var.agency_name
  policy_names = ["NATReadOnlyPolicy"]
  trust_policy = jsonencode(
    {
      Version = "5.0"
      Statement = [
        {
          Effect = "Allow"
          Action = ["sts:agencies:assumeWithSAML"]
          Principal = {
            Federated = [huaweicloud_identityv5_saml_provider.test.urn]
          }
          Condition = {
            StringEquals = {
              "saml:aud" = [var.saml_login_url]
            }
          }
        },
      ]
    }
  )
}
```

## Argument Reference

The following arguments are supported:

* `name` - (Required, String, ForceNew) Specifies the name of trust agency. The name is a string of `1` to `64`
  characters. Only English letters, digits, underscores (_), plus (+), equals (=), commas (,), dots (.), ats (@) and
  hyphens (-) are allowed.  
  Changing this will create a new trust agency.

* `trust_policy` - (Required, String) Specifies the trust policy of the trust agency, in JSON format.
  It can be updated in place. Formatting differences, such as whitespace or key order, do not cause a change.  
  The trust policy uses the following elements:
  + `Version` - The policy version. The value is fixed to **5.0**.
  + `Statement` - The list of statements. Each statement contains:
    - `Effect` - **Allow** or **Deny**.
    - `Principal` - Who can assume the agency. Supported keys are:
      **Service**, the service principal of a cloud service, such as **service.APIG**;
      **IAM**, the ID of a trusted account;
      **Federated**, the URN of a SAML or OIDC identity provider, in the format
      `iam::{account_id}:samlProvider:{provider_name}` or `iam::{account_id}:oidcProvider:{provider_name}`.
      The `urn` attribute of `huaweicloud_identityv5_saml_provider` and `huaweicloud_identityv5_oidc_provider` returns
      this value.
    - `Action` - The assume actions to allow. Use **sts:agencies:assume** for the **Service** and **IAM** principals,
      **sts:agencies:assumeWithSAML** for a SAML identity provider and **sts:agencies:assumeWithOIDC** for an OIDC
      identity provider.
    - `Condition` - (Optional) The conditions under which the statement applies, in the format
      `{"<operator>": {"<condition_key>": ["<value>", ...]}}`, for example with the **StringEquals** or
      **StringMatch** operators. For an OIDC identity provider, the **oidc:iss** (issuer) and **oidc:aud** (audience,
      the client ID) keys are mandatory and **oidc:sub** (subject) is recommended. For a SAML identity provider, use
      **saml:aud** to check the login URL.

  For details, see [JSON Element Reference](https://support.huaweicloud.com/intl/en-us/usermanual-iam5/iam_01_1289.html),
  [Creating a Trust Agency for an OIDC Identity Provider](https://support.huaweicloud.com/intl/en-us/usermanual-iam5/iam_01_1304.html)
  and [Creating a Trust Agency for a SAML Identity Provider](https://support.huaweicloud.com/intl/en-us/usermanual-iam5/iam_01_1303.html).

* `policy_names` - (Optional, List) Specifies the names of one or more identity policies to attach to the trust
  agency. Both system-defined identity policies, such as **NATReadOnlyPolicy**, and custom identity policies, such as
  those managed by `huaweicloud_identityv5_policy`, are supported. Role and policy names of the IAM v3 permission model
  cannot be used here.

* `path` - (Optional, String, ForceNew) Specifies the resource path. It is made of several strings, each containing one
  or more English letters, digits, underscores (_), plus (+), equals (=), comma (,), dots (.), at (@) and hyphens (-),
  and must be ended with slash (/). Such as **foo/bar/**. It's a part of the uniform resource name. Default is empty.  
  Changing this will create a new trust agency.

* `max_session_duration` - (Optional, Int) Specifies the maximum session duration of the trust agency, in seconds.
  The value ranges from `3,600` to `43,200`. Default value is `3,600`.

* `description` - (Optional, String) Specifies the description of the trust agency.

* `tags` - (Optional, Map) Specifies the tags of the trust agency.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The trust agency ID.

* `urn` - The uniform resource name of the trust agency. Format is `iam::$accountID:agency:$path$agencyName` where
  `$accountID` is IAM account ID, `$path` is `path`, `$agencyName` is `name`.

* `created_at` - The time when the trust agency was created.

## Timeouts

This resource provides the following timeouts configuration options:

* `create` - Default is 10 minutes.
* `update` - Default is 10 minutes.

## Import

Trust agencies can be imported using the `id`, e.g.

```bash
$ terraform import huaweicloud_identity_trust_agency.test <id>
```
