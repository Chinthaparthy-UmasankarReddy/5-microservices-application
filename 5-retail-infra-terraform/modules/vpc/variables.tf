variable "vpc_cidr" {
  type        = string
  description = "The base IPv4 CIDR allocation envelope for the VPC scope"
}

variable "environment" {
  type        = string
  description = "Deployment environment scope tag identifier"
}

variable "cluster_name" {
  type        = string
  description = "The name of the cluster used to align cloud-provider tagging rules"
}