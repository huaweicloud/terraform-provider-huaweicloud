# Variable definitions for authentication
variable "region_name" {
  description = "The region where resources will be created"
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

# Variable definitions for VPC and network
variable "vpc_name" {
  description = "The VPC name"
  type        = string
}

variable "vpc_cidr" {
  description = "The CIDR block of the VPC"
  type        = string
  default     = "192.168.0.0/16"
}

variable "subnet_name" {
  description = "The subnet name"
  type        = string
}

variable "subnet_cidr" {
  description = "The CIDR block of the subnet"
  type        = string
  default     = ""
  nullable    = false
}

variable "gateway_ip" {
  description = "The gateway IP address of the subnet"
  type        = string
  default     = ""
  nullable    = false
}

variable "security_group_name" {
  description = "The security group name"
  type        = string
}

# Variable definitions for RDS instances
variable "rds1_name" {
  description = "The name of the first RDS instance"
  type        = string
}

variable "rds2_name" {
  description = "The name of the second RDS instance"
  type        = string
}

variable "rds_flavor" {
  description = "The flavor of the RDS instances"
  type        = string
  default     = "rds.mysql.x1.large.2.ha"
}

variable "rds1_fixed_ip" {
  description = "The fixed IP address of the first RDS instance"
  type        = string
  default     = "192.168.0.50"
}

variable "rds2_fixed_ip" {
  description = "The fixed IP address of the second RDS instance"
  type        = string
  default     = "192.168.0.51"
}

variable "db_password" {
  description = "The password for the RDS root user and DRS database connections"
  type        = string
  sensitive   = true
}

variable "db_name" {
  description = "The name of the database to be synchronized"
  type        = string
  default     = "test"
}

# Variable definitions for DRS job and maintenance operations
variable "job_name" {
  description = "The name of the primary DRS job"
  type        = string
}

variable "job_description" {
  description = "The description of the DRS job"
  type        = string
  default     = ""
}

variable "db_user" {
  description = "The database user name used by the RDS instances and DRS job"
  type        = string
  default     = "root"
}

variable "limit_speed" {
  description = "The speed limit of the DRS job. If not specified, the job is not limited"

  type = object({
    speed      = string
    start_time = string
    end_time   = string
  })

  default = null
}

variable "cloned_job_name" {
  description = "The name of the DRS job cloned from the running job"
  type        = string
}

variable "enable_task_retry" {
  description = "Whether to retry the failed tasks of the job"
  type        = bool
  default     = false
}

variable "dr_job_id" {
  description = "The ID of an existing disaster recovery DRS job used for the primary/standby switchover. If omitted, the switchover is skipped"
  type        = string
  default     = ""
  nullable    = false
}
