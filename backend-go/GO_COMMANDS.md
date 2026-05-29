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
