# Create a GeminiDB memory mapping

This example provides best practice code for using Terraform to create a GeminiDB memory mapping in HuaweiCloud.

## Prerequisites

* A HuaweiCloud account
* Terraform installed
* HuaweiCloud access key and secret key (AK/SK)

## Required Variables

The following variables need to be configured:

### Authentication Variables

* `region_name` - The region where the resource is located
* `access_key`  - The access key of the IAM user
* `secret_key`  - The secret key of the IAM user

### Resource Variables

#### Required Variables

* `vpc_name` - The name of the VPC
* `subnet_name` - The CIDR block of the subnet
* `security_group_name` - The name of the security group
* `rds_instance_name` - The name of the RDS instance
* `geminidb_instance_name` - The name of the GeminiDB instance

#### Optional Variables

* `availability_zones` - The availability zones to which the RDS instance belongs (default: [])
* `vpc_cidr` - The CIDR block of the VPC (default: "192.168.0.0/16")
* `subnet_cidr` - The CIDR block of the subnet (default: "")
* `subnet_gateway_ip` - The gateway IP of the subnet (default: "")
* `instance_flavor` - The flavor of the RDS instance (default: "")
* `db_type` - The DB engine of the RDS instance (default: "MySQL")
* `db_version` - The database version of the RDS instance (default: "8.0")
* `group_type` - The performance specification (default: "dedicated")
* `instance_mode` - The mode of the RDS instance (default: "ha")
* `ha_replication_mode` - The replication mode for the standby DB instance (default: "async")
* `instance_password` - The database instance password (default: "")
* `db_port` - The database port of the RDS instance (default: 3306)
* `volume_type` - The volume type of the RDS instance (default: "CLOUDSSD")
* `volume_size` - The volume size of the RDS instance (default: 40)
* `flavor_vcpus` - The number of vCPUs (default: 1)
* `flavor_engine` - The type of the database engine (default: "redis")
* `instance_mode_type` - The type of the GeminiDB instance (default: "Replication")
* `database_type` - The database type of the GeminiDB instance (default: "redis")
* `database_version` - The database version of the GeminiDB instance (default: "5.0")
* `storage_engine` - The storage engine of the database (default: "rocksDB")
* `node_num` - The node quantity (default: 2)
* `disk_size` - The disk size of the GeminiDB instance (default: 8)
* `disk_type` - The disk type of the GeminiDB instance (default: "ULTRAHIGH")
* `charging_mode` - The charging mode of the GeminiDB instance (default: "postPaid")
* `period_unit` - The period unit of the GeminiDB instance, only required when `charging_mode` is `prePaid` (default: null)
* `period` - The period of the GeminiDB instance, only required when `charging_mode` is `prePaid` (default: null)
* `auto_renew` - The auto renew of the GeminiDB instance (default: "false")

## Usage

* Copy this example script to your `main.tf`.

* Create a `terraform.tfvars` file and fill in the required variables:

  ```hcl
  vpc_name               = "your_vpc_name"
  subnet_name            = "your_subnet_name"
  security_group_name    = "your_security_group_name"
  rds_instance_name      = "your_rds_instance"
  geminidb_instance_name = "your_geminidb_instance"
  ```

* Initialize Terraform:

  ```bash
  $ terraform init
  ```

* Review the Terraform plan:

  ```bash
  $ terraform plan
  ```

* Apply the configuration:

  ```bash
  $ terraform apply
  ```

* To clean up the resources:

  ```bash
  $ terraform destroy
  ```

## Note

* Make sure to keep your credentials secure and never commit them to version control
* The creation of the RDS and GeminiDB instance takes about 30 to 60 minutes
* All resources will be created in the specified region

## Requirements

| Name | Version |
| ---- | ---- |
| terraform | >= 1.1.0 |
| huaweicloud | >= 1.92.0 |
