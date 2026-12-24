# Create a GeminiDB high risk command

This example provides best practice code for using Terraform to create a GeminiDB high risk command in HuaweiCloud.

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
* `instance_name` - The name of the GeminiDB instance
* `command_origin_name` - The original high risk command
* `command_name` - The renamed name of the command

#### Optional Variables

* `availability_zone` - The availability zone to which the GeminiDB instance belongs (default: "")
* `vpc_cidr` - The CIDR block of the VPC (default: "192.168.0.0/16")
* `subnet_cidr` - The CIDR block of the subnet (default: "")
* `instance_password` - The database instance password (default: "")
* `instance_mode` - The type of the GeminiDB instance (default: "Cluster")
* `database_type` - The database type of the GeminiDB instance (default: "redis")
* `database_version` - The database version of the GeminiDB instance (default: "5.0")
* `storage_engine` - The storage engine of the database (default: "rocksDB")
* `node_num` - The node quantity (default: 2)
* `disk_size` - The disk size of the GeminiDB instance (default: 4)
* `disk_type` - The disk type of the GeminiDB instance (default: "ULTRAHIGH")
* `flavor_spec_code` - The resource specification code of the GeminiDB instance (default: "geminidb.redis.medium.2")
* `charging_mode` - The charging mode of the GeminiDB instance (default: "postPaid")
* `period_unit` - The period unit of the GeminiDB instance, only required when `charging_mode` is `prePaid` (default: null)
* `period` - The period of the GeminiDB instance, only required when `charging_mode` is `prePaid` (default: null)
* `auto_renew` - The auto renew of the GeminiDB instance (default: "false")

## Usage

* Copy this example script to your `main.tf`.

* Create a `terraform.tfvars` file and fill in the required variables:

  ```hcl
  vpc_name            = "your_vpc_name"
  subnet_name         = "your_subnet_name"
  security_group_name = "your_security_group_name"
  instance_name       = "your_instance_name"
  command_origin_name = "the_command_name"
  command_name        = "the_command_renamed_name"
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
* The creation of the GeminiDB instance takes about 30 to 60 minutes
* All resources will be created in the specified region

## Requirements

| Name | Version |
| ---- | ---- |
| terraform | >= 1.1.0 |
| huaweicloud | >= 1.94.0 |
