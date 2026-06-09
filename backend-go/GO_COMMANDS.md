# Go 실행/빌드 명령어

이 프로젝트는 루트에 `go.mod`와 `main.go`가 있으므로 `backend-go` 폴더에서 명령을 실행하면 된다.

```powershell
cd D:\sources\JumpRopeHist\backend-go
```

## 의존성 설치/정리

처음 받았거나 의존성이 꼬였을 때:

```powershell
go mod download
go mod tidy
```

## 실행

`.env` 파일을 읽어서 서버를 실행한다.

```powershell
go run .
```

## DB 마이그레이션

현재 프로젝트에는 React/Prisma의 `prisma migrate` 같은 별도 DB 마이그레이션 CLI가 없다.

`go.mod` 기준 DB 관련 도구는 아래만 들어 있다.

```text
gorm.io/gorm
gorm.io/driver/postgres
```

즉 지금은 별도 `migrate` 명령어를 쓰지 않고, 서버 시작 시 `main.go`의 `AutoMigrate`가 테이블을 자동 생성/갱신한다.

따라서 `classes` 같은 새 테이블을 DB에 반영하려면 백엔드를 재시작하면 된다.

```powershell
cd D:\sources\JumpRopeHist\backend-go
go run .
```

서버 시작 로그에 아래 문구가 보이면 마이그레이션 코드가 실행된 것이다.

```text
✅ 테이블 마이그레이션 완료!
```

만약 `relation "classes" does not exist`가 계속 나오면 `.env`의 DB 접속 정보가 실제 확인 중인 DB와 같은지 먼저 확인한다.

Prisma처럼 명령으로 관리하려면 Go에서는 보통 아래 중 하나를 새로 도입한다.

```text
goose
golang-migrate
Atlas
gormigrate
```

이 프로젝트에는 아직 도입된 것이 없으므로, 지금 당장 쓸 수 있는 명령은 `go run .`뿐이다. 운영/배포까지 생각하면 `goose`나 `golang-migrate`를 도입해서 SQL 파일로 관리하는 방식을 권장한다.

현재 `.env` 기준 서버 주소:

```text
http://localhost:1010
```

헬스 체크:

```powershell
curl http://localhost:1010/health
```

## 빌드

윈도우 실행 파일 생성:

```powershell
go build -o main.exe .
```

빌드된 파일 실행:

```powershell
.\main.exe
```

## 테스트

전체 패키지 테스트:

```powershell
go test ./...
```

상세 로그까지 보기:

```powershell
go test -v ./...
```

## 자주 쓰는 확인 명령

Go 버전 확인:

```powershell
go version
```

모듈 이름 확인:

```powershell
go list -m
```

전체 패키지 확인:

```powershell
go list ./...
```

## 참고

- 이 프로젝트의 모듈 이름은 `jump-rope-hist`이다.
- `go.mod`의 Go 버전은 `1.25.3`으로 잡혀 있다.
- 실행 시 DB 접속, JWT, RSA 키 경로는 `.env` 값에 의존한다.
- PowerShell에서 프로필 스크립트 실행 정책 경고가 떠도 Go 명령 자체가 실패한 것이 아니면 무시해도 된다.
