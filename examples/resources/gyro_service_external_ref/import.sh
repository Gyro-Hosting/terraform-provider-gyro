# Import by service id (the number shown in the client area)
terraform import gyro_service_external_ref.backup_bucket 12345

# ... or by the reference itself
terraform import gyro_service_external_ref.backup_bucket ref/gyro-proje-s3-1
