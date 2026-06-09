resource "aws_db_subnet_group" "rds" {
  name       = "${var.environment}-rds-subnet-group"
  subnet_ids = var.database_subnet_ids
}

resource "aws_db_instance" "postgres" {
  identifier           = "prod-retail-db"
  allocated_storage    = 20
  storage_type         = "gp3"
  engine               = "postgres"
  
  # FIX ADDED HERE: Upgrade minor version alignment to match available AWS region pools
  engine_version       = "15" 
  
  instance_class       = "db.t3.micro"
  db_name                = "retail_prod_db"
  username               = var.db_username
  password               = var.db_password # In production, sync this dynamically via AWS Secrets Manager
  db_subnet_group_name   = aws_db_subnet_group.rds.name
  vpc_security_group_ids = [var.rds_sg_id]
  #skip_final_snapshot    = var.environment == "prod" ? false : true
  #multi_az               = var.environment == "prod" ? true : false
  #storage_encrypted      = true
  skip_final_snapshot        = false
  final_snapshot_identifier  = "retail-db-dev-final-snapshot-${uuid()}" 


  tags = {
    Environment = var.environment
  }
}