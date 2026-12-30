output "backend_health_url" {
  description = "로컬에서 Go 백엔드 헬스체크를 확인할 URL"
  value       = "http://localhost:${var.backend_external_port}/health"
}

output "backend_container_name" {
  description = "생성된 Go 백엔드 컨테이너 이름"
  value       = docker_container.backend.name
}

output "postgres_container_name" {
  description = "생성된 PostgreSQL 컨테이너 이름"
  value       = docker_container.postgres.name
}

output "postgres_local_endpoint" {
  description = "호스트에서 접근 가능한 PostgreSQL 주소"
  value       = "localhost:${var.db_external_port}/${var.db_name}"
}

output "docker_network_name" {
  description = "생성된 Docker 네트워크 이름"
  value       = docker_network.jumprope.name
}
