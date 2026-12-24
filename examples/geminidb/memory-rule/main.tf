data "huaweicloud_availability_zones" "test" {
  count = length(var.availability_zones) == 0 ? 1 : 0
}

resource "huaweicloud_vpc" "test" {
  name = var.vpc_name
  cidr = var.vpc_cidr
}

resource "huaweicloud_vpc_subnet" "test" {
  vpc_id     = huaweicloud_vpc.test.id
  name       = var.subnet_name
  cidr       = var.subnet_cidr == "" ? cidrsubnet(huaweicloud_vpc.test.cidr, 8, 0) : var.subnet_cidr
  gateway_ip = var.subnet_gateway_ip == "" ? cidrhost(cidrsubnet(huaweicloud_vpc.test.cidr, 8, 0), 1) : var.subnet_gateway_ip
}

resource "huaweicloud_networking_secgroup" "test" {
  name                 = var.security_group_name
  delete_default_rules = true
}

data "huaweicloud_rds_flavors" "test" {
  count = var.instance_flavor == "" ? 1 : 0

  db_type       = var.db_type
  db_version    = var.db_version
  group_type    = var.group_type
  instance_mode = var.instance_mode
}

resource "random_password" "test" {
  count            = var.instance_password == "" ? 1 : 0

  length           = 12
  special          = true
  override_special = "!@%^*-_=+"
  min_upper        = 1
  min_lower        = 1
  min_numeric      = 1
  min_special      = 1
}

resource "huaweicloud_rds_instance" "test" {
  name                = var.rds_instance_name
  ha_replication_mode = var.ha_replication_mode
  flavor              = var.instance_flavor == "" ? try(data.huaweicloud_rds_flavors.test[0].flavors[0].name, null) : var.instance_flavor
  security_group_id   = huaweicloud_networking_secgroup.test.id
  subnet_id           = huaweicloud_vpc_subnet.test.id
  vpc_id              = huaweicloud_vpc.test.id
  availability_zone   = length(var.availability_zones) == 0 ? try(slice(data.huaweicloud_availability_zones.test[0].names, 0, 2)) : var.availability_zones

  db {
    password = var.instance_password != "" ? var.instance_password : try(random_password.test[0].result, null)
    type     = var.db_type
    version  = var.db_version
    port     = var.db_port
  }

  volume {
    type = var.volume_type
    size = var.volume_size
  }
}

data "huaweicloud_gaussdb_nosql_flavors" "test" {
  vcpus  = var.flavor_vcpus
  engine = var.flavor_engine
}

resource "huaweicloud_geminidb_instance" "test" {
  name              = var.geminidb_instance_name
  availability_zone = try(data.huaweicloud_gaussdb_nosql_flavors.test.flavors[0].availability_zones[0], null)
  vpc_id            = huaweicloud_vpc.test.id
  subnet_id         = huaweicloud_vpc_subnet.test.id
  security_group_id = huaweicloud_networking_secgroup.test.id
  password          = var.instance_password != "" ? var.instance_password : try(random_password.test[0].result, null)
  mode              = var.instance_mode_type

  datastore {
    type           = var.database_type
    version        = var.database_version
    storage_engine = var.storage_engine
  }

  flavor {
    num       = var.node_num
    size      = var.disk_size
    storage   = var.disk_type
    spec_code = try(data.huaweicloud_gaussdb_nosql_flavors.test.flavors[0].name, null)
  }

  charging_mode = var.charging_mode
  period_unit   = var.period_unit
  period        = var.period
  auto_renew    = var.auto_renew
}

resource "huaweicloud_geminidb_memory_mapping" "test" {
  source_instance_id = huaweicloud_rds_instance.test.id
  target_instance_id = huaweicloud_geminidb_instance.test.id
}

resource "huaweicloud_geminidb_memory_rule" "test" {
  dbcache_mapping_id = huaweicloud_geminidb_memory_mapping.test.id
  name               = var.memory_rule_name
  source_db_schema   = var.source_db_schema
  source_db_table    = var.source_db_table
  storage_type       = var.storage_type
  target_database    = var.target_database
  key_prefix         = var.key_prefix
  key_columns        = var.key_columns
  value_columns      = var.value_columns
  key_separator      = var.key_separator
  value_separator    = var.value_separator
  ttl                = var.key_ttl
}
