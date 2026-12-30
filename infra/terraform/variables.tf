variable "docker_host" {
  description = "Docker daemon 주소 (null이면 OS 기본값 또는 DOCKER_HOST 사용)"
  type        = string
  default     = null
}

variable "project_name" {
  description = "Docker 리소스 이름 접두어"
  type        = string
  default     = "jumprope"
}

variable "backend_image_tag" {
  description = "Go 백엔드 Docker 이미지 태그"
  type        = string
  default     = "v1"
}

variable "backend_port" {
  description = "Go 백엔드 컨테이너 내부 포트"
  type        = number
  default     = 8080
}

variable "backend_external_port" {
  description = "호스트에 노출할 Go 백엔드 포트"
  type        = number
  default     = 1010
}

variable "db_external_port" {
  description = "호스트에 노출할 PostgreSQL 포트 (로컬 5432 충돌 방지용 기본 5433)"
  type        = number
  default     = 5433
}

variable "db_user" {
  description = "PostgreSQL 사용자명"
  type        = string
  default     = "jumprope"
}

variable "db_password" {
  description = "PostgreSQL 비밀번호 (로컬 개발/검증용 기본값)"
  type        = string
  default     = "jumprope-local-dev"
  sensitive   = true
}

variable "db_name" {
  description = "PostgreSQL 데이터베이스명"
  type        = string
  default     = "jumprope"
}

variable "jwt_secret" {
  description = "JWT 서명 시크릿 (로컬 개발/검증용 기본값)"
  type        = string
  default     = "local-dev-jwt-secret-change-me"
  sensitive   = true
}
