# Import by server id (the service id shown in the client area)
terraform import gyro_server.web 47466

# ... or by your own reference (external_ref) on the server
terraform import gyro_server.web ref/gyro-proje-web-1
