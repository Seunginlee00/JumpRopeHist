terraform {
  required_version = ">= 1.5.0"

  required_providers {
    docker = {
      source  = "kreuzwerker/docker"
      version = "~> 3.0"
    }
  }
}

provider "docker" {
  # 기본값(null)이면 OS에 맞는 로컬 Docker 소켓/파이프를 자동 감지합니다.
  # - Windows Docker Desktop: npipe:////./pipe/docker_engine
  # - macOS / Linux: unix:///var/run/docker.sock
  host = var.docker_host
}
