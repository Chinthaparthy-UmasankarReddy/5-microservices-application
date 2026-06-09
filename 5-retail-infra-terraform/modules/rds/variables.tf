variable "environment" {
  type        = string
  description = "Environment identifier context tag"
}

variable "database_subnet_ids" {
  type        = list(string)
  description = "Array allocation containing private data isolation network subnets"
}

variable "rds_sg_id" {
  type        = string
  description = "Security group firewall target ID wrapping database visibility"
}

variable "db_username" {
  type        = string
  description = "Root administrative username for database engines"
}

variable "db_password" {
  type        = string
  description = "Root administrative secret authorization key for database engines"
  sensitive   = true
}