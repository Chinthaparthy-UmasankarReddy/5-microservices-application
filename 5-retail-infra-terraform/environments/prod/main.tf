

module "vpc" {
  source       = "../../modules/vpc"
  vpc_cidr     = "10.0.0.0/16"
  environment  = "prod"
  cluster_name = "prod-retail-eks-cluster"
}

module "security_groups" {
  source      = "../../modules/security_groups"
  vpc_id      = module.vpc.vpc_id
  environment = "prod"
}

module "eks" {
  source             = "../../modules/eks"
  cluster_name       = "prod-retail-eks-cluster"
  environment        = "prod"
  vpc_id             = module.vpc.vpc_id
  private_subnet_ids = module.vpc.private_app_subnet_ids
  cluster_sg_id      = module.security_groups.eks_cluster_sg_id
  node_sg_id         = module.security_groups.eks_nodes_sg_id
}

module "rds" {
  source              = "../../modules/rds"
  environment         = "prod"
  database_subnet_ids = module.vpc.private_db_subnet_ids
  rds_sg_id           = module.security_groups.rds_sg_id
  db_username         = var.prod_db_username
  db_password         = var.prod_db_password
}