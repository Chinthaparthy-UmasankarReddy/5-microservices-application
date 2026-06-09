variable "aws_region" {
  type        = string
  description = "Target AWS data center region hosting the retail cluster"
  default     = "ap-south-1"
}

variable "prod_db_username" {
  type        = string
  description = "Master administrative database login username profile"
  sensitive   = true
}

variable "prod_db_password" {
  type        = string
  description = "Master administrative database login protection string"
  sensitive   = true
}