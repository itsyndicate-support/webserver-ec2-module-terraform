environment           = "production"
http_instance_type    = "t3.small"
db_instance_type      = "t3.small"
http_root_volume_size = 20
db_root_volume_size   = 20

http_instance_names = [
  "instance-http-1-prod",
  "instance-http-2-prod"
]

db_instance_names = [
  "instance-db-1-prod",
  "instance-db-2-prod",
  "instance-db-3-prod"
]