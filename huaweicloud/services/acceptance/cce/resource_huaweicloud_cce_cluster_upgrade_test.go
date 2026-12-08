package cce

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/services/acceptance"
	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/services/acceptance/common"
)

// clusterUpgradeNodeAZ returns the availability zone expression used by the upgrade case. By default
// the zone is taken from the availability zones data source, so the case stays portable; the
// HW_ACC_NODE_AZ variable is an escape hatch for an environment whose first zone supports neither the
// node stock nor the disk type.
func clusterUpgradeNodeAZ() string {
	if az := os.Getenv("HW_ACC_NODE_AZ"); az != "" {
		return fmt.Sprintf("%q", az)
	}
	return "local.zones[0]"
}

// clusterUpgradeNodeFlavor returns the flavor expression used by the upgrade case. By default the
// flavor is taken from the compute flavors data source, so the case stays portable; the
// HW_ACC_NODE_FLAVOR variable is an escape hatch for an environment whose data source reports a
// flavor that has no stock in the selected zone.
func clusterUpgradeNodeFlavor() string {
	if flavor := os.Getenv("HW_ACC_NODE_FLAVOR"); flavor != "" {
		return fmt.Sprintf("%q", flavor)
	}
	return "data.huaweicloud_compute_flavors.test.ids[0]"
}

// TestAccClusterUpgrade_isPostCheck_basic covers the upgrade path where the post-check is enabled.
// The post-check is only accepted once the upgrade task is bound to the Cluster point of the upgrade
// workflow, so this case exercises the binding and the post-check together.
func TestAccClusterUpgrade_isPostCheck_basic(t *testing.T) {
	var (
		name = acceptance.RandomAccResourceNameWithDash()
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			acceptance.TestAccPreCheck(t)
		},
		ProviderFactories: acceptance.TestAccProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccClusterUpgrade_isPostCheck_basic(name),
				// there is nothing to check, if no error occurred, that means the test is successful
			},
		},
	})
}

func testAccClusterUpgrade_isPostCheck_basic(name string) string {
	return fmt.Sprintf(`
%[1]s

resource "huaweicloud_cce_cluster_upgrade" "test" {
  depends_on = [huaweicloud_cce_node.test]

  cluster_id     = huaweicloud_cce_cluster.test.id
  target_version = "v1.37"
  is_postcheck   = true

  strategy {
    type = "inPlaceRollingUpdate"
    in_place_rolling_update {
      user_defined_step = 20
    }
  }

  # the risk checklist reports an informational item as failed, and the add-on check cannot turn
  # green right after the cluster is created
  skipped_check_item_list {
    name = "UpgradeRiskChecklist"
  }
  skipped_check_item_list {
    name = "AddonLimit"
  }
}
`, testAccClusterUpgrade_postCheckBase(name), name)
}

func testAccClusterUpgrade_postCheckBase(name string) string {
	return fmt.Sprintf(`
%[1]s

data "huaweicloud_availability_zones" "test" {}

# the IES zones are listed by the data source as well, and they have no node stock
locals {
  zones = [for z in data.huaweicloud_availability_zones.test.names : z if !can(regex("ies", z))]
}

data "huaweicloud_compute_flavors" "test" {
  availability_zone = %[3]s
  performance_type  = "normal"
  cpu_core_count    = 2
  memory_size       = 4
}

resource "huaweicloud_cce_cluster" "test" {
  name                   = "%[2]s"
  flavor_id              = "cce.s1.small"
  cluster_version        = "v1.36"
  vpc_id                 = huaweicloud_vpc.test.id
  subnet_id              = huaweicloud_vpc_subnet.test.id
  container_network_type = "overlay_l2"
  container_network_cidr = "172.16.0.0/24"
  service_network_cidr   = "172.17.0.0/16"

  lifecycle {
    ignore_changes = [
      cluster_version
    ]
  }
}

resource "huaweicloud_cce_node" "test" {
  count = 2

  cluster_id        = huaweicloud_cce_cluster.test.id
  name              = "%[2]s-${count.index}"
  flavor_id         = %[4]s
  availability_zone = %[3]s
  password          = "Test@1234"

  root_volume {
    size       = 40
    volumetype = "SSD"
  }

  data_volumes {
    size       = 100
    volumetype = "SSD"
  }
}
`, common.TestVpc(name), name, clusterUpgradeNodeAZ(), clusterUpgradeNodeFlavor())
}

func TestAccClusterUpgrade_basic(t *testing.T) {
	var (
		name = acceptance.RandomAccResourceNameWithDash()
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			acceptance.TestAccPreCheck(t)
		},
		ProviderFactories: acceptance.TestAccProviderFactories,
		CheckDestroy:      nil,
		Steps: []resource.TestStep{
			{
				Config: testAccClusterUpgrade_basic(name),
				// there is nothing to check, if no error occurred, that means the test is successful
			},
		},
	})
}

func testAccClusterUpgrade_base(name string) string {
	return fmt.Sprintf(`
%[1]s

data "huaweicloud_availability_zones" "test" {}

data "huaweicloud_compute_flavors" "test" {
  availability_zone = data.huaweicloud_availability_zones.test.names[0]
  performance_type  = "normal"
  cpu_core_count    = 2
  memory_size       = 4
}

resource "huaweicloud_cce_cluster" "test" {
  name                   = "%[2]s"
  flavor_id              = "cce.s1.small"
  cluster_version        = "v1.28"
  vpc_id                 = huaweicloud_vpc.test.id
  subnet_id              = huaweicloud_vpc_subnet.test.id
  container_network_type = "overlay_l2"
  container_network_cidr = "172.16.0.0/24"
  service_network_cidr   = "172.17.0.0/16"

  lifecycle {
    ignore_changes = [
      cluster_version
    ]
  }
}

resource "huaweicloud_cce_node" "test" {
  count = 2

  cluster_id        = huaweicloud_cce_cluster.test.id
  name              = "%[2]s-${count.index}"
  flavor_id         = data.huaweicloud_compute_flavors.test.ids[0]
  availability_zone = data.huaweicloud_availability_zones.test.names[0]
  password          = "Test@1234"

  root_volume {
    size       = 40
    volumetype = "SSD"
  }

  data_volumes {
    size       = 100
    volumetype = "SSD"
  }
}

resource "huaweicloud_cce_node_pool" "test" {
  cluster_id               = huaweicloud_cce_cluster.test.id
  name                     = "%[2]s"
  os                       = "EulerOS 2.9"
  flavor_id                = data.huaweicloud_compute_flavors.test.ids[0]
  initial_node_count       = 2
  availability_zone        = data.huaweicloud_availability_zones.test.names[0]
  password                 = "Test@1234"
  scall_enable             = false
  min_node_count           = 0
  max_node_count           = 0
  scale_down_cooldown_time = 0
  priority                 = 0
  type                     = "vm"

  root_volume {
    size       = 40
    volumetype = "SSD"
  }
  data_volumes {
    size       = 100
    volumetype = "SSD"
  }
}

`, common.TestVpc(name), name)
}

func testAccClusterUpgrade_basic(name string) string {
	return fmt.Sprintf(`
%[1]s

resource "huaweicloud_cce_cluster_upgrade" "test" {
  cluster_id     = huaweicloud_cce_cluster.test.id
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
              "${huaweicloud_cce_node.test[0].name}"
            ],
            "operator" : "="
          },
          "priority" : 1
        },
        {
          "nodeSelector" : {
            "key" : "name",
            "value" : [
              "${huaweicloud_cce_node.test[1].name}"
            ],
            "operator" : "="
          },
          "priority" : 2
        }
      ]
    )
  }

  nodepool_order = {
    "DefaultPool"                          = 1
    "${huaweicloud_cce_node_pool.test.id}" = 2
  }
}
`, testAccClusterUpgrade_base(name), name)
}
