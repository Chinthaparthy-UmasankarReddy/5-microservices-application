output "rds_instance_endpoint" {
  value       = aws_db_instance.postgres.endpoint
  description = "Network endpoint used to route system service queries to database tables"
}