# Manage the Full Lifecycle of a DRS Synchronization Job

This example provides best practice code for using Terraform to manage the full lifecycle of a
Data Replication Service (DRS) real-time synchronization job in HuaweiCloud. The example first
creates the prerequisite VPC, subnet, security group, and two RDS MySQL instances (source and
destination), then validates the job name, creates a DRS synchronization job, updates its name
and synchronization policy, selects synchronization objects, sets the object definer, and finally
starts, pauses, and stops the job.

## Prerequisites

* A HuaweiCloud account
* Terraform installed
* HuaweiCloud access key and secret key (AK/SK)

## Variable Introduction

The following variables need to be configured:

### Authentication Variables

* `region_name` - The region where resources will be created
* `access_key` - The access key of the IAM user
* `secret_key` - The secret key of the IAM user

### Resource Variables

#### Required Variables

* `vpc_name` - The VPC name
* `subnet_name` - The subnet name
* `security_group_name` - The security group name
* `rds1_name` - The name of the first RDS instance
* `rds2_name` - The name of the second RDS instance
* `db_password` - The password for the RDS root user and DRS database connections
* `job_name` - The initial name of the DRS job
* `updated_job_name` - The new name of the DRS job after the name update operation

#### Optional Variables

* `vpc_cidr` - The CIDR block of the VPC (default: "192.168.0.0/16")
* `subnet_cidr` - The CIDR block of the subnet (default: "")
* `gateway_ip` - The gateway IP address of the subnet (default: "")
* `rds_flavor` - The flavor of the RDS instances (default: "rds.mysql.x1.large.2.ha")
* `rds1_fixed_ip` - The fixed IP address of the first RDS instance (default: "192.168.0.50")
* `rds2_fixed_ip` - The fixed IP address of the second RDS instance (default: "192.168.0.51")
* `db_user` - The database username used by the RDS instances and DRS job (default: "root")
* `db_name` - The name of the database to be synchronized (default: "test")
* `job_description` - The description of the DRS job (default: "")
* `job_stop_mode` - The way to stop the DRS job, valid values are `single`, `batch` and `none` (default: "single")

## Usage

* Copy this example script to your `main.tf`.

* Create a `terraform.tfvars` file and fill in the required variables:

  ```hcl
  vpc_name            = "your_vpc_name"
  subnet_name         = "your_subnet_name"
  security_group_name = "your_security_group_name"
  rds1_name           = "your_rds_name_1"
  rds2_name           = "your_rds_name_2"
  rds1_fixed_ip       = "192.168.0.50"
  rds2_fixed_ip       = "192.168.0.51"
  db_password         = "TestDrs@123"
  db_name             = "test"
  job_name            = "your_drs_job_name"
  updated_job_name    = "your_updated_drs_job_name"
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
* The creation of the DRS job takes about 10-15 minutes
* This example creates the VPC, subnet, security group, two RDS MySQL instances, the database to be
  synchronized on both instances, and the DRS job with its name validation, configuration updates,
  object selection, definer setting, start, pause, and stop actions
* The two RDS instances are created with the fixed IP addresses `rds1_fixed_ip` and `rds2_fixed_ip`,
  both of them must be in the CIDR block of the subnet
* The `huaweicloud_drs_job` resource is created with `is_start_job = false` and `is_pre_check = false`
  so that pre-start operations (such as updating policies and selecting objects) can be performed
  while the job is in the `CONFIGURATION` status
* The `source_db.0.password`, `destination_db.0.password`, `force_destroy`, `name`, and
  `description` attributes are ignored in lifecycle changes since they are not returned by the API
  or are updated by subsequent resources
* Action resources (such as `huaweicloud_drs_job_update`, `huaweicloud_drs_batch_select_objects`,
  `huaweicloud_drs_start_job`, `huaweicloud_drs_batch_pause_task`, and `huaweicloud_drs_stop_job`)
  are one-time action resources; deleting them will not clear the corresponding request record,
  but will only remove the resource information from the tf state file
* All resources will be created in the specified region

## Requirements

| Name | Version    |
| ---- |------------|
| terraform | >= 1.1.0   |
| huaweicloud | >= 1.100.0 |
