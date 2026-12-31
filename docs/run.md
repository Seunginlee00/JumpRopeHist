# 로컬 실행 및 검증 가이드

## 사전 준비

- **Go** `1.25+`
- **PostgreSQL** `14+`
- **Node.js** `20+` & `npm` (React 웹 실행 시)
- **Flutter SDK** `3.11+` (Flutter 앱 실행 시)

---

## 1. Go 백엔드 실행 (`backend-go`)

```bash
cd backend-go
cp .env.example .env
```

`.env` 파일에 PostgreSQL 접속 정보와 `JWT_SECRET`을 입력한 뒤 서버를 실행합니다.

```bash
go mod download
go run .
```

- 서버 시작 시 GORM `AutoMigrate`로 테이블이 자동 생성되고 기본 줄넘기 종목 5개가 시드됩니다.
- 기본 주소: `http://localhost:1010`
- 헬스 체크: `curl http://localhost:1010/health`

### 백엔드 검증

```bash
go vet ./...
go test -v ./...
go build ./...
```

---

## 2. React 웹 프론트엔드 실행 (`frontend-react`)

```bash
cd frontend-react
cp .env.example .env.local
npm install
npm run dev
```

- 기본 접속 주소: `http://localhost:5173`
- 기본 API 주소는 `.env.local`의 `VITE_API_BASE_URL` (기본값 `http://127.0.0.1:1010`)을 따릅니다.

### 웹 프론트엔드 검증

```bash
npm run lint
npm run build
```

---

## 3. Flutter 모바일 프론트엔드 실행 (`frontend`)

```bash
cd frontend
flutter pub get
flutter run -d chrome
```

### Flutter 검증

```bash
flutter analyze
flutter test
```
