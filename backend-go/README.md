# JumpRopeHist Backend (Go)

Gin + GORM + PostgreSQL 기반 REST API 서버입니다. React 웹(`../frontend-react`)과 Flutter 앱(`../frontend`) 클라이언트에 인증, 학교/반/학생/보호자 관리, 출석부, 줄넘기 기록, 통계 API를 제공합니다.

## 실행 방법

```bash
cp .env.example .env
# .env에 DB 접속 정보 및 JWT_SECRET 설정

go mod download
go run .
```

- 기본 포트: `1010` (`SERVER_PORT`로 변경 가능)
- 헬스 체크: `GET http://localhost:1010/health`
- 서버 시작 시 GORM `AutoMigrate`로 테이블이 자동 반영되며 기본 줄넘기 종목 5개가 시드됩니다.

## 검증 및 빌드

```bash
go vet ./...
go test -v ./...
go build ./...
```

## 관련 문서

- [시스템 아키텍처 및 인증 흐름](../docs/architecture.md)
- [데이터 모델 (ERD & 스키마)](../docs/data-model.md)
- [REST API 명세](../docs/api-contract.md)
