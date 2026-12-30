locals {
  backend_context = abspath("${path.module}/../../backend-go")
}

resource "docker_network" "jumprope" {
  name = "${var.project_name}-net"
}

resource "docker_volume" "postgres_data" {
  name = "${var.project_name}-pgdata"
}

resource "docker_image" "postgres" {
  name         = "postgres:16-alpine"
  keep_locally = true
}

resource "docker_container" "postgres" {
  name    = "${var.project_name}-postgres"
  image   = docker_image.postgres.image_id
  restart = "unless-stopped"

  env = [
    "POSTGRES_USER=${var.db_user}",
    "POSTGRES_PASSWORD=${var.db_password}",
    "POSTGRES_DB=${var.db_name}",
    "TZ=Asia/Seoul",
  ]

  networks_advanced {
    name    = docker_network.jumprope.name
    aliases = ["postgres"]
  }

  ports {
    internal = 5432
    external = var.db_external_port
  }

  volumes {
    volume_name    = docker_volume.postgres_data.name
    container_path = "/var/lib/postgresql/data"
  }

  healthcheck {
    test     = ["CMD-SHELL", "pg_isready -U ${var.db_user} -d ${var.db_name}"]
    interval = "5s"
    timeout  = "3s"
    retries  = 10
  }
}

# Windows Docker Desktop 환경에서 kreuzwerker/docker의 legacy build(npipe tar 스트리밍)가
# unpigz 오류를 일으키는 이슈가 있어, 네이티브 Docker BuildKit CLI로 이미지를 빌드합니다.
resource "terraform_data" "backend_image" {
  triggers_replace = {
    tag             = var.backend_image_tag
    dockerfile_sha1 = filesha1("${local.backend_context}/Dockerfile")
    gomod_sha1      = filesha1("${local.backend_context}/go.mod")
    main_sha1       = filesha1("${local.backend_context}/main.go")
    database_sha1   = filesha1("${local.backend_context}/config/database.go")
  }

  provisioner "local-exec" {
    working_dir = local.backend_context
    command     = "docker build -t ${var.project_name}-backend:${var.backend_image_tag} ."
  }
}

resource "docker_container" "backend" {
  name    = "${var.project_name}-backend"
  image   = "${var.project_name}-backend:${var.backend_image_tag}"
  restart = "on-failure"

  depends_on = [
    docker_container.postgres,
    terraform_data.backend_image,
  ]

  lifecycle {
    replace_triggered_by = [terraform_data.backend_image]
  }

  env = [
    "DB_HOST=${docker_container.postgres.name}",
    "DB_PORT=5432",
    "DB_USER=${var.db_user}",
    "DB_PASSWORD=${var.db_password}",
    "DB_NAME=${var.db_name}",
    "JWT_SECRET=${var.jwt_secret}",
    "SERVER_PORT=${var.backend_port}",
    "GIN_MODE=release",
  ]

  networks_advanced {
    name = docker_network.jumprope.name
  }

  ports {
    internal = var.backend_port
    external = var.backend_external_port
  }
}
