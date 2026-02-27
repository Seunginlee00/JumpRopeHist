# Go 백엔드 프로젝트 셋업 완료 ✅

## 프로젝트 구조

```
backend-go/
├── main.go                    # 앱 진입점
├── go.mod / go.sum            # 의존성 관리
├── .env.example               # 환경변수 템플릿
├── config/
│   └── database.go            # PostgreSQL 연결 (GORM)
├── models/
│   ├── base.go                # 공통 BaseModel (임베딩용)
│   ├── user.go                # User (관리자/유저)
│   ├── exercise_type.go       # ExerciseType (운동 종목)
│   └── record.go              # Record (줄넘기 기록)
├── handlers/
│   ├── auth.go                # 로그인/회원가입 (bcrypt + JWT)
│   ├── admin.go               # 관리자: 종목 CRUD, 유저/기록 조회
│   └── user.go                # 유저: 종목 조회, 기록 입력/조회
├── middleware/
│   └── auth.go                # JWT 인증 + 관리자 권한 미들웨어
├── routes/
│   └── routes.go              # 라우터 설정
└── utils/
    └── jwt.go                 # JWT 토큰 생성/파싱
```

## API 엔드포인트

| Method | Path | 설명 | 인증 |
|--------|------|------|------|
| `GET` | `/health` | 헬스체크 | 없음 |
| `POST` | `/api/auth/register` | 회원가입 | 없음 |
| `POST` | `/api/auth/login` | 로그인 | 없음 |
| `GET` | `/api/admin/exercise-types` | 종목 목록 | Admin |
| `POST` | `/api/admin/exercise-types` | 종목 추가 | Admin |
| `PUT` | `/api/admin/exercise-types/:id` | 종목 수정 | Admin |
| `DELETE` | `/api/admin/exercise-types/:id` | 종목 삭제 | Admin |
| `GET` | `/api/admin/users` | 소속 유저 목록 | Admin |
| `GET` | `/api/admin/records` | 소속 유저 기록 | Admin |
| `GET` | `/api/user/exercise-types` | 종목 조회 | User |
| `POST` | `/api/user/records` | 기록 입력 | User |
| `GET` | `/api/user/records` | 내 기록 조회 | User |
| `GET` | `/api/user/records/:date` | 날짜별 기록 | User |

## 빌드 검증

- ✅ `go build ./...` — 컴파일 성공 (exit code 0)
- ✅ `go vet ./...` — 코드 분석 통과 (이슈 없음)

## 다음 단계 (서버 실행)

1. [.env.example](file:///d:/sources/JumpRopeHist/backend-go/.env.example)을 `.env`로 복사 후 DB 정보 수정
2. PostgreSQL에 `jump_rope_hist` 데이터베이스 생성
3. `go run main.go` 로 서버 시작
