# ------------------------------------------------------------------------------
# Prerequisite Infrastructure
# ------------------------------------------------------------------------------
resource "huaweicloud_vpc" "test" {
  name = var.vpc_name
  cidr = var.vpc_cidr
}

resource "huaweicloud_vpc_subnet" "test" {
  vpc_id     = huaweicloud_vpc.test.id
  name       = var.subnet_name
  cidr       = var.subnet_cidr == "" ? cidrsubnet(huaweicloud_vpc.test.cidr, 8, 0) : var.subnet_cidr
  gateway_ip = var.gateway_ip == "" ? cidrhost(cidrsubnet(huaweicloud_vpc.test.cidr, 8, 0), 1) : var.gateway_ip
}

resource "huaweicloud_networking_secgroup" "test" {
  name                 = var.security_group_name
  delete_default_rules = true
}

resource "huaweicloud_networking_secgroup_rule" "test" {
  count = 2

  security_group_id = huaweicloud_networking_secgroup.test.id
  ethertype         = "IPv4"
  remote_ip_prefix  = "192.168.0.0/16"
  protocol          = "tcp"
  direction         = count.index == 0 ? "ingress" : "egress"
  ports             = count.index == 0 ? "3306" : null
}

data "huaweicloud_availability_zones" "test" {}

resource "huaweicloud_rds_instance" "test" {
  count = 2

  depends_on = [huaweicloud_networking_secgroup_rule.test]

  name                = count.index == 0 ? var.rds1_name : var.rds2_name
  flavor              = var.rds_flavor
  security_group_id   = huaweicloud_networking_secgroup.test.id
  subnet_id           = huaweicloud_vpc_subnet.test.id
  vpc_id              = huaweicloud_vpc.test.id
  fixed_ip            = count.index == 0 ? var.rds1_fixed_ip : var.rds2_fixed_ip
  ha_replication_mode = "semisync"

  availability_zone = [
    try(data.huaweicloud_availability_zones.test.names[0], ""),
    try(data.huaweicloud_availability_zones.test.names[3], ""),
  ]

  db {
    password = var.db_password
    type     = "MySQL"
    version  = "5.7"
    port     = 3306
  }

  volume {
    type = "CLOUDSSD"
    size = 40
  }
}

resource "huaweicloud_rds_mysql_database" "test" {
  count = 2

  instance_id   = huaweicloud_rds_instance.test[count.index].id
  name          = var.db_name
  character_set = "utf8"
}

# ------------------------------------------------------------------------------
# DRS Job Creation & Pre-Start Configuration
# ------------------------------------------------------------------------------
resource "huaweicloud_drs_name_validation" "test" {
  name = var.job_name
  type = "trans"
}

data "huaweicloud_drs_node_types" "test" {
  engine_type = "mysql"
  type        = "sync"
  direction   = "up"
}

resource "huaweicloud_drs_job" "test" {
  depends_on = [huaweicloud_drs_name_validation.test]

  name                    = var.job_name
  type                    = "sync"
  engine_type             = "mysql"
  direction               = "up"
  node_type               = try(data.huaweicloud_drs_node_types.test.node_types[0], null)
  net_type                = "vpc"
  migration_type          = "FULL_INCR_TRANS"
  description             = var.job_description
  force_destroy           = true
  is_start_job            = false
  is_pre_check            = false
  destination_db_readnoly = false
  charging_mode           = "postPaid"

  source_db {
    engine_type = "mysql"
    ip          = huaweicloud_rds_instance.test[0].fixed_ip
    port        = 3306
    user        = var.db_user
    password    = var.db_password
    vpc_id      = huaweicloud_rds_instance.test[0].vpc_id
    subnet_id   = huaweicloud_rds_instance.test[0].subnet_id
  }

  destination_db {
    region      = huaweicloud_rds_instance.test[1].region
    ip          = huaweicloud_rds_instance.test[1].fixed_ip
    port        = 3306
    engine_type = "mysql"
    user        = var.db_user
    password    = var.db_password
    instance_id = huaweicloud_rds_instance.test[1].id
    subnet_id   = huaweicloud_rds_instance.test[1].subnet_id
  }

  policy_config {
    filter_ddl_policy = "drop_database"
    conflict_policy   = "overwrite"
    index_trans       = true
  }

  lifecycle {
    ignore_changes = [
      source_db.0.password,
      destination_db.0.password,
      force_destroy,
      name,
      description,
    ]
  }
}

# Update the job name, description, and synchronization policy.
resource "huaweicloud_drs_job_update" "test" {
  count = 2

  job_id = huaweicloud_drs_job.test.id
  type   = count.index == 0 ? "name" : "policy"

  dynamic "base_info" {
    for_each = count.index == 0 ? [1] : []

    content {
      name        = var.updated_job_name
      description = var.job_description
    }
  }

  dynamic "policy_config" {
    for_each = count.index == 1 ? [1] : []

    content {
      sync_type_policy  = "tableStructure,constraintData,tableData"
      conflict_policy   = "overwrite"
      filter_ddl_policy = "drop_database"
      index_trans       = true
      ddl_trans         = true
    }
  }

  lifecycle {
    ignore_changes = [job_id]
  }
}

# Select the database object to be synchronized.
resource "huaweicloud_drs_batch_select_objects" "test" {
  depends_on = [huaweicloud_drs_job_update.test]

  jobs {
    job_id        = huaweicloud_drs_job.test.id
    selected      = true
    sync_database = true

    job {
      id          = huaweicloud_rds_mysql_database.test[0].name
      object_type = "database"
      object_name = huaweicloud_rds_mysql_database.test[0].name
      select      = "true"
    }
  }
}

resource "huaweicloud_drs_batch_set_definer" "test" {
  depends_on = [huaweicloud_drs_batch_select_objects.test]

  jobs {
    job_id          = huaweicloud_drs_job.test.id
    replace_definer = true
  }
}

# ------------------------------------------------------------------------------
# Start, Pause, and Stop Operations
# ------------------------------------------------------------------------------
resource "huaweicloud_drs_start_job" "test" {
  depends_on = [huaweicloud_drs_batch_set_definer.test]

  job_id = huaweicloud_drs_job.test.id

  lifecycle {
    ignore_changes = [job_id]
  }
}

resource "huaweicloud_drs_batch_pause_task" "test" {
  depends_on = [huaweicloud_drs_start_job.test]

  jobs {
    job_id     = huaweicloud_drs_job.test.id
    pause_mode = "all"
  }
}

resource "huaweicloud_drs_stop_job" "test" {
  count = var.job_stop_mode == "single" ? 1 : 0

  depends_on = [huaweicloud_drs_batch_pause_task.test]

  job_id        = huaweicloud_drs_job.test.id
  is_force_stop = true

  lifecycle {
    ignore_changes = [job_id]
  }
}

resource "huaweicloud_drs_jobs_batch_stop" "test" {
  count = var.job_stop_mode == "batch" ? 1 : 0

  depends_on = [huaweicloud_drs_batch_pause_task.test]

  jobs {
    job_id        = huaweicloud_drs_job.test.id
    is_force_stop = true
  }
}
