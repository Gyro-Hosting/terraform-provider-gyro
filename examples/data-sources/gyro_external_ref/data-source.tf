# Find the service that has exactly this reference (case-sensitive). Fails when no service has it.
data "gyro_external_ref" "web" {
  external_ref = "gyro-proje-web-1"
}

output "web_service" {
  value = {
    id           = data.gyro_external_ref.web.service_id
    type         = data.gyro_external_ref.web.type         # e.g. server
    status       = data.gyro_external_ref.web.status       # e.g. active
    product_line = data.gyro_external_ref.web.product_line # e.g. cloud_server
  }
}
