---
subcategory: "Cloud Container Engine (CCE)"
layout: "huaweicloud"
page_title: "HuaweiCloud: huaweicloud_cce_cluster_upgrade"
description: |-
  Use this resource to upgrade a CCE cluster within HuaweiCloud.
---

# huaweicloud_cce_cluster_upgrade

Use this resource to upgrade a CCE cluster within HuaweiCloud.

## Example Usage

### Basic Usage

```hcl
variable "cluster_id" {}
variable "nodepool_id" {}
variable "node_name_1" {}
variable "node_name_2" {}
variable "project_id" {}

resource "huaweicloud_cce_cluster_upgrade" "test" {
  cluster_id     = var.cluster_id
  target_version = "v1.29"

  strategy {
    type = "inPlaceRollingUpdate"

    in_place_rolling_update {
      user_defined_step = 20
    }
  }

  node_order = {
    "DefaultPool" = jsonencode(
      [
        {
          "nodeSelector" : {
            "key" : "name",
            "value" : [
              "${var.node_name_1}"
            ],
            "operator" : "="
          },
          "priority" : 1
        },
        {
          "nodeSelector" : {
            "key" : "name",
            "value" : [
              "${var.node_name_2}"
            ],
            "operator" : "="
          },
          "priority" : 2
        }
      ]
    )
  }

  nodepool_order = {
    "DefaultPool"        = 1
    "${var.nodepool_id}" = 2
  }

  addons {
    addon_template_name = "autoscaler"
    operation           = "batch"
    version             = "1.29.17"
    values {
      basic_json = jsonencode({
        "cceEndpoint" : "https://cce.cn-north-4.myhuaweicloud.com",
        "ecsEndpoint" : "https://ecs.cn-north-4.myhuaweicloud.com",
        "image_version" : "1.29.17",
        "region" : "cn-north-4",
        "swr_addr" : "swr.cn-north-4.myhuaweicloud.com",
        "swr_user" : "hwofficial"
      })
      custom_json = jsonencode(merge(
        jsondecode(data.huaweicloud_cce_addon_template.test.spec).parameters.custom,
        {
          cluster_id = huaweicloud_cce_cluster.test.id
          tenant_id  = var.project_id
          logLevel   = 3
        }
      ))
      flavor_json = jsonencode(jsondecode(data.huaweicloud_cce_addon_template.test.spec).parameters.flavor1)
    }
  }
}

```

~> Deleting cluster upgrade resource is not supported, it will only be removed from the state.  
  When the cluster is upgraded, the `cluster_version` will be changed. You can ignore the change as below.

```hcl
resource "huaweicloud_cce_cluster" "test" {
    ...

  lifecycle {
    ignore_changes = [
      ignore_changes = [ cluster_version ]
    ]
  }
}
```

## Argument Reference

The following arguments are supported:

* `region` - (Optional, String, ForceNew) The region in which to create the CCE cluster upgrade resource.
  If omitted, the provider-level region will be used. Changing this parameter will create a new resource.

* `cluster_id` - (Required, String, NonUpdatable) Specifies the cluster ID.

* `target_version` - (Required, String, NonUpdatable) Specifies the target version, e.g. **v1.29.13-r10**.

* `current_version` - (Optional, String, NonUpdatable) Specifies the current version, e.g. **v1.28.15-r30**.

* `strategy` - (Required, List, NonUpdatable) Specifies the upgrade strategy.
  The [strategy](#strategy) structure is documented below.

* `skipped_check_item_list` - (Optional, List, NonUpdatable) Specifies the skipped check items
  The [skipped_check_item_list](#skipped_check_item_list) structure is documented below.

* `addons` - (Optional, List, NonUpdatable) Specifies the add-on configuration list
  The [addons](#addons) structure is documented below.

* `node_order` - (Optional, Map, NonUpdatable) Specifies the upgrade sequence of nodes in the node pools.
  The key is the node pool ID, **DefaultPool** indicates the default pool.
  The value is a json string which indicates the priority of nodes in this pool. Please check the example.

* `nodepool_order` - (Optional, Map, NonUpdatable) Specifies the upgrade sequence of node pools, in key-value pairs.
  The key is the node pool ID, **DefaultPool** indicates the default pool.
  The value is the priority of the node pool. **0** indicating the lowest priority.
  A larger value indicates a higher priority.

* `is_only_upgrade` - (Optional, String, NonUpdatable) Specifies whether to perform pre-upgrade checks during the cluster
  upgrade process. When the parameter is not set, the field is not sent and the service keeps its own default, which
  means the service performs the pre-upgrade check and the upgrade task is not bound to the **Cluster** point of the
  upgrade workflow. Setting it to **true** lets the service skip its own check, because the resource has already run the
  pre-check itself and reuses a successful result while it is still valid, and binds the upgrade task to the **Cluster**
  point, which the post-check relies on. Setting it to **false** also leaves the **Cluster** point without a task.
  Value options: **true**, **false**.

* `is_snapshot` - (Optional, Bool, NonUpdatable) Specifies whether the cluster is snapshotted.

* `is_postcheck` - (Optional, Bool, NonUpdatable) Specifies whether to run postcheck. Enabling it submits
  `is_only_upgrade` as **true** so that the upgrade task is bound to the **Cluster** point of the upgrade workflow;
  declaring it together with an explicit `is_only_upgrade = "false"` is rejected before the upgrade starts.

<a name="addons"></a>
The `addons` block supports:

* `addon_template_name` - (Required, String, NonUpdatable) Specifies the add-on name.

* `operation` - (Required, String, NonUpdatable) Specifies the execution action.
  For current upgrades, the value can be **patch**.

* `version` - (Required, String, NonUpdatable) Specifies the target add-on version.
  The target add-on version must match the target cluster version.

* `values` - (Optional, List, NonUpdatable) Specifies the add-on template installation parameters.
  These parameters vary depending on the add-on. The [values](#values) is documented below.

<a name="values"></a>
The `values` block supports:

* `basic_json` - (Optional, String, NonUpdatable) Specifies the json string vary depending on the add-on.

* `custom_json` - (Optional, String, NonUpdatable) Specifies the json string vary depending on the add-on.

* `flavor_json` - (Optional, String, NonUpdatable) Specifies the json string vary depending on the add-on.

~> Arguments which can be passed to the `basic_json`, `custom_json` and `flavor_json` add-on parameters depends on
  the add-on type and version. For more detailed description of add-ons
  see [Deploy AutoScaler Addon](https://hcbp.gitbook.io/huaweicloud-provider/best-practices/cce/addon_autoscaler)

<a name="strategy"></a>
The `strategy` block supports:

* `type` - (Required, String, NonUpdatable) Specifies the upgrade strategy type.
  The value can be **inPlaceRollingUpdate**.

* `in_place_rolling_update` - (Optional, List, NonUpdatable) Specifies the in-place upgrade settings.
  It's mandatory when the `type` is set to **inPlaceRollingUpdate**.
  The [in_place_rolling_update](#in_place_rolling_update) structure is documented below.

<a name="skipped_check_item_list"></a>
The `skipped_check_item_list` block supports:

* `name` - (Optional, String, NonUpdatable) Specifies the name of the skipped checked item.

* `resource_selector` - (Optional, List, NonUpdatable) Specifies the resource tag selector. This parameter is available
  only for node check, but not for cluster check or add-on check.
  The [resource_selector](#resource_selector) structure is documented below.

<a name="resource_selector"></a>
The `resource_selector` block supports:

* `key` - (Required, String, NonUpdatable) Specifies the tag key.

* `operator` - (Required, String, NonUpdatable) Specifies the logical operators of labels. Value options: **In**.

* `values` - (Optional, String, NonUpdatable) Specifies the tag value list.

<a name="in_place_rolling_update"></a>
The `in_place_rolling_update` block supports:

* `user_defined_step` - (Optional, Int, NonUpdatable) Specifies the node upgrade step.
  The value ranges from **1** to **40**. The recommended value is **20**.

## Attribute Reference

In addition to all arguments above, the following attributes are exported:

* `id` - The resource ID in UUID format.

* `workflow_id` - The ID of the workflow that orchestrates the current upgrade task.
  An interrupted upgrade is resumed on the same workflow, so the stages that already succeeded are not
  executed again. The resource records itself in the state as soon as the upgrade task is triggered, so a
  failure that happens after that point, for example while waiting for the upgrade or the post-check to
  complete, leaves the resource in the state and a plain apply will not run the workflow again. Remove it
  from the state with `terraform state rm <this resource address>` and apply again, or apply with
  `terraform apply -replace=<this resource address>` when its configuration is unchanged, to run the
  remaining stages on the same workflow when a reusable workflow is still recorded, instead of starting a
  new upgrade. Note that `-replace` is rejected at plan time together with a change of a non-updatable
  argument, so changing one of them always requires removing the resource from the state first.

* `workflow_status` - The phase of the upgrade workflow.
  The value can be **Init**, **Queuing**, **Running**, **Success**, **Cancel**, **Pending** or **Failed**.
  **Pending** means a stage has failed and the workflow can be resumed, and **Failed** is a phase value that the
  service may report for the workflow itself. Both are resumed on the same workflow, which resumes the failed
  stage instead of starting a new one; see `workflow_id` above for how to trigger that once the resource is
  recorded in the state.

## Timeouts

This resource provides the following timeouts configuration options:

* `create` - Default is 60 minutes.
