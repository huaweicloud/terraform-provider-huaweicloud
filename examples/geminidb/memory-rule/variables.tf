# Variable definitions for authentication
variable "region_name" {
  description = "The region where the resource is located"
  type        = string
}

variable "access_key" {
  description = "The access key of the IAM user"
  type        = string
  sensitive   = true
}

variable "secret_key" {
  description = "The secret key of the IAM user"
  type        = string
  sensitive   = true
}

# Variable definitions for resources/data sources
variable "availability_zones" {
  description = "The availability zones to which the RDS instance belongs"
  type        = list(string)
  default     = []
  nullable    = false
}

variable "vpc_name" {
  description = "The name of the VPC"
  type        = string
}

variable "vpc_cidr" {
  description = "The CIDR block of the VPC"
  type        = string
  default     = "192.168.0.0/16"
}

variable "subnet_name" {
  description = "The name of the subnet"
  type        = string
}

variable "subnet_cidr" {
  description = "The CIDR block of the subnet"
  type        = string
  default     = ""
  nullable    = false
}

variable "subnet_gateway_ip" {
  description = "The gateway IP of the subnet"
  type        = string
  default     = ""
  nullable    = false
}

variable "security_group_name" {
  description = "The name of the security group"
  type        = string
}

variable "instance_flavor" {
  description = "The flavor of the RDS instance"
  type        = string
  default     = ""
  nullable    = false
}

variable "db_type" {
  description = "The DB engine of the RDS instance"
  type        = string
  default     = "MySQL"
}

variable "db_version" {
  description = "The database version of the RDS instance"
  type        = string
  default     = "8.0"
}

variable "group_type" {
  description = "The performance specification"
  type        = string
  default     = "dedicated"
}

variable "instance_mode" {
  description = "The mode of the RDS instance"
  type        = string
  default     = "ha"
}

variable "instance_password" {
  description = "The database instance password"
  sensitive   = true
  type        = string
  default     = ""
}

variable "rds_instance_name" {
  description = "The name of the RDS instance"
  type        = string
}

variable "ha_replication_mode" {
  description = "The replication mode for the standby DB instance"
  type        = string
  default     = "async"
}

variable "db_port" {
  description = "The database port of the RDS instance"
  type        = number
  default     = 3306
}

variable "volume_type" {
  description = "The volume type of the RDS instance"
  type        = string
  default     = "CLOUDSSD"
}

variable "volume_size" {
  description = "The volume size of the RDS instance"
  type        = number
  default     = 40
}

variable "flavor_vcpus" {
  description = "The number of vCPUs"
  type        = number
  default     = 1
}

variable "flavor_engine" {
  description = "The type of the database engine"
  type        = string
  default     = "redis"
}

variable "geminidb_instance_name" {
  description = "The name of the GeminiDB instance"
  type        = string
}

variable "instance_mode_type" {
  description = "The type of the GeminiDB instance"
  type        = string
  default     = "Replication"
}

variable "database_type" {
  description = "The database type of the GeminiDB instance"
  type        = string
  default     = "redis"
}

variable "database_version" {
  description = "The database version of the GeminiDB instance"
  type        = string
  default     = "5.0"
}

variable "storage_engine" {
  description = "The storage engine of the database"
  type        = string
  default     = "rocksDB"
}

variable "node_num" {
  description = "The node quantity"
  type        = number
  default     = 2
}

variable "disk_size" {
  description = "The disk size of the GeminiDB instance"
  type        = number
  default     = 8
}

variable "disk_type" {
  description = "The disk type of the GeminiDB instance"
  type        = string
  default     = "ULTRAHIGH"
}

variable "charging_mode" {
  description = "The charging mode of the GeminiDB instance"
  type        = string
  default     = "postPaid"
}

variable "period_unit" {
  description = "The period unit of the GeminiDB instance"
  type        = string
  default     = null
}

variable "period" {
  description = "The period of the GeminiDB instance"
  type        = number
  default     = null
}

variable "auto_renew" {
  description = "The auto renew of the GeminiDB instance"
  type        = string
  default     = "false"
}

variable "memory_rule_name" {
  description = "The name of the memory acceleration rule"
  type        = string
}

variable "source_db_schema" {
  description = "The source database"
  type        = string
}

variable "source_db_table" {
  description = "The source database table"
  type        = string
}

variable "storage_type" {
  description = "The storage type of the destination database"
  type        = string
  default     = "hash"
}

variable "target_database" {
  description = "The destination database"
  type        = string
  default     = "0"
}

variable "key_prefix" {
  description = "The key prefix"
  type        = string
  default     = "prefix"
}

variable "key_columns" {
  description = "The columns used by mapped keys"
  type        = list(string)
}

variable "value_columns" {
  description = "The columns used by mapped values"
  type        = list(string)
}

variable "key_separator" {
  description = "The key separator of a mapping"
  type        = string
  default     = "."
}

variable "value_separator" {
  description = "The value separator of a mapping"
  type        = string
  default     = ";"
}

variable "key_ttl" {
  description = "The lifetime of a key, in ms"
  type        = string
  default     = "2592000000"
}
