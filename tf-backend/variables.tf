variable "state_bucket_name" {
  type    = string
  default = "ronchese66-webserver-ec2-tfstate"
}

variable "state_key" {
  type    = string
  default = "terraform.tfstate"
}

variable "github_subject" {
  type    = string
  default = "repo:ronchese66@149719053/webserver-ec2-module-terraform@1475844438"
}