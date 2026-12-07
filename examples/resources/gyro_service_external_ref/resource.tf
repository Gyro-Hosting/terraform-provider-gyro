# Put your own unique reference (e.g. your CRM or order id) on any existing service:
# Object Storage, container environment, backup space, load balancer, domain, ...
resource "gyro_service_external_ref" "backup_bucket" {
  service_id   = gyro_storage.backup.id
  external_ref = "gyro-proje-s3-1"
}

# Do not manage the same service from two places. For a gyro_server use its own
# external_ref attribute; a gyro_service_external_ref on the same server makes the
# two resources overwrite each other on every apply (a plan that never settles).
