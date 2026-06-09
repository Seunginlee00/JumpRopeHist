# Run Frontend and Backend

- 테스트 계정 
이 문서는 JumpRopeHist 개발 중 Go 백엔드와 Flutter 프론트를 함께 실행하는 방법을 정리한다.

## 1. Backend 실행

PowerShell을 하나 열고 백엔드 폴더로 이동한다.

```powershell
cd D:\sources\JumpRopeHist\backend-go
```

처음 실행하거나 의존성이 꼬였을 때만 의존성을 정리한다.

```powershell
go mod download
go mod tidy
```

서버를 실행한다.

```powershell
go run .
```

현재 `.env` 기준 백엔드 주소는 아래와 같다.

```text
http://localhost:1010
```

헬스 체크는 아래 명령으로 확인한다.

```powershell
curl http://localhost:1010/health
```

## 2. Frontend 실행

PowerShell을 하나 더 열고 프론트 폴더로 이동한다.

```powershell
cd D:\sources\JumpRopeHist\frontend
```

처음 실행하거나 패키지가 없을 때 의존성을 받는다.

```powershell
flutter pub get
```

Chrome 장치가 보이는지 확인한다.

```powershell
flutter devices
```

Chrome 기준으로 프론트를 실행한다.

```powershell
flutter run -d chrome
```

## 실행 순서

1. 백엔드를 먼저 `go run .`으로 실행한다.
2. 백엔드가 `http://localhost:1010`에서 켜졌는지 확인한다.
3. 프론트를 `flutter run -d chrome`으로 실행한다.

## 참고

- 백엔드는 `.env` 값을 사용하므로 DB 접속 정보, JWT, RSA 키 경로가 올바르게 준비되어 있어야 한다.
- 프론트 코드에서 백엔드 API 주소는 현재 `127.0.0.1:1010` 기준으로 연결된 부분이 있다.
- 실행 후 문제가 생기면 백엔드 콘솔 로그와 Flutter 콘솔 로그를 각각 확인한다.
