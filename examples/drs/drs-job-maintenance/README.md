# Perform Maintenance Operations on a DRS Synchronization Job

This example provides best practice code for using Terraform to perform operational maintenance on a
Data Replication Service (DRS) real-time synchronization job in HuaweiCloud. The example first
creates the prerequisite VPC, subnet, security group, two RDS MySQL instances (source and
destination), and a running DRS synchronization job, then clones the job, modifies database
passwords, stops the cloned job, and batch deletes the finished cloned job.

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
* `job_name` - The name of the primary DRS job
* `cloned_job_name` - The name of the DRS job cloned from the running job

#### Optional Variables

* `vpc_cidr` - The CIDR block of the VPC (default: "192.168.0.0/16")
* `subnet_cidr` - The CIDR block of the subnet (default: "")
* `gateway_ip` - The gateway IP address of the subnet (default: "")
* `rds_flavor` - The flavor of the RDS instances (default: "rds.mysql.x1.large.2.ha")
* `rds1_fixed_ip` - The fixed IP address of the first RDS instance (default: "192.168.0.50")
* `rds2_fixed_ip` - The fixed IP address of the second RDS instance (default: "192.168.0.51")
* `db_name` - The name of the database to be synchronized (default: "test")
* `job_description` - The description of the DRS job (default: "")
* `db_user` - The database username used by the RDS instances and DRS job (default: "root")
* `limit_speed` - The speed limit of the DRS job, it is not limited by default (default: null)
  + `speed` - The transmission speed limit in MB/s, the value range is `1` to `9999`
  + `start_time` - The start time of the speed limit in **hh:mm** UTC format (whole hour, e.g. **01:00**)
  + `end_time` - The end time of the speed limit in **hh:mm** UTC format (must end at `59` minutes, e.g. **15:59**)
* `dr_job_id` - The ID of an existing disaster recovery DRS job used for the primary/standby switchover (default: "")

## Usage

* Copy this example script to your `main.tf`.

* Create a `terraform.tfvars` file and fill in the required variables:

  ```hcl
  vpc_name            = "tf-test-drs-vpc"
  subnet_name         = "tf-test-drs-subnet"
  security_group_name = "tf-test-drs-sg"
  rds1_name           = "tf-test-rds-source"
  rds2_name           = "tf-test-rds-dest"
  db_password         = "YourDBPassword@123"
  job_name            = "tf-test-drs-job"
  cloned_job_name     = "tf-test-drs-job-cloned"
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
  synchronized on both instances, and the primary DRS job along with job cloning, password
  modification, stop, and batch deletion operations
* The two RDS instances are created with the fixed IP addresses `rds1_fixed_ip` and `rds2_fixed_ip`,
  both of them must be in the CIDR block of the subnet
* The `source_db.0.password`, `destination_db.0.password`, and `force_destroy` attributes are
  ignored in lifecycle changes since they are not returned by the API or may change during runtime
* `huaweicloud_drs_job_clone` creates a separate DRS job in the `CONFIGURATION` status, and
  deleting it only removes the resource from the Terraform state file. In this example,
  `huaweicloud_drs_stop_job` forces the cloned job into the finished state and
  `huaweicloud_drs_batch_delete_jobs` deletes it automatically so no residual jobs remain on the
  cloud
* Action resources (such as `huaweicloud_drs_batch_select_objects`, `huaweicloud_drs_start_job`,
  `huaweicloud_drs_pwd_batch_modify`, `huaweicloud_drs_stop_job`, and
  `huaweicloud_drs_batch_delete_jobs`) are one-time action resources; deleting them will not clear
  the corresponding request record, but will only remove the resource information from the tf state
  file
* `huaweicloud_drs_batch_retry_task` (`enable_task_retry = true`) is only valid when the job is in
  a failed state, and `huaweicloud_drs_job_primary_standby_switch` (`dr_job_id`) is only applicable
  to existing disaster recovery (DR) jobs
* All resources will be created in the specified region

## Requirements

| Name | Version   |
| ---- |-----------|
| terraform | >= 1.1.0  |
| huaweicloud | >= 1.98.0 |
