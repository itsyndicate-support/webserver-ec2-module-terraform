terraform {
  backend "s3" {
    bucket       = "ronchese66-webserver-ec2-tfstate"
    region       = "us-east-1"
    encrypt      = true
    use_lockfile = false
  }
}