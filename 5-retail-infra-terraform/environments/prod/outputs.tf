output "vpc_id" {
  value       = module.vpc.vpc_id
  description = "The unique identification hash of the generated VPC network infrastructure"
}

output "eks_cluster_name" {
  value       = module.eks.cluster_name
  description = "The assigned name identifying the EKS control plane cluster state"
}

output "eks_cluster_endpoint" {
  value       = module.eks.cluster_endpoint
  description = "The public API server access gateway link of the cluster control plane"
}

output "rds_endpoint" {
  value       = module.rds.rds_instance_endpoint
  description = "The internal domain connection string pointing to the private database instance"
}