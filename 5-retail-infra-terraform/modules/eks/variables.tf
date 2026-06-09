variable "cluster_name" {
  type        = string
  description = "Global targeted identity text naming the cluster target instance"
}

variable "environment" {
  type        = string
  description = "Target orchestration pipeline stage context label"
}

variable "vpc_id" {
  type        = string
  description = "VPC backing network binding identification pointer"
}

variable "private_subnet_ids" {
  type        = list(string)
  description = "Array set of private application subnets hosting compute node assets"
}

variable "cluster_sg_id" {
  type        = string
  description = "Security firewall assignment ID for control plane networking"
}

variable "node_sg_id" {
  type        = string
  description = "Security firewall assignment ID for worker compute networking"
}