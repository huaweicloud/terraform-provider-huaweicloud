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
variable "availability_zone" {
  description = "The availability zone to which the GeminiDB instance belongs"
  type        = string
  default     = ""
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

variable "instance_password" {
  description = "The database instance password"
  sensitive   = true
  type        = string
  default     = ""
}

variable "instance_name" {
  description = "The name of the GeminiDB instance"
  type        = string
}

variable "instance_mode" {
  description = "The type of the GeminiDB instance"
  type        = string
  default     = "Cluster"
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
  default     = 4
}

variable "disk_type" {
  description = "The disk type of the GeminiDB instance"
  type        = string
  default     = "ULTRAHIGH"
}

variable "flavor_spec_code" {
  description = "The resource specification code of the GeminiDB instance"
  type        = string
  default     = "geminidb.redis.medium.2"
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

variable "command_origin_name" {
  description = "The original high risk command"
  type        = string
}

variable "command_name" {
  description = "The renamed name of the command"
  type        = string
}
