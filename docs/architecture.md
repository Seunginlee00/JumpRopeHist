# 시스템 아키텍처

## 1. 전체 구조

JumpRopeHist는 **단일 Go REST API 서버**에 **React 반응형 웹(`frontend-react`)**과 **Flutter 모바일 앱(`frontend`)**이 함께 연동되는 구조입니다.

```mermaid
flowchart LR
    Web["React Web (Vite + TS)\nVercel 배포"] -->|HTTPS / REST API| API
    App["Flutter App (Android / iOS)"] -->|HTTPS / REST API| API

    subgraph Backend["Go Backend (Gin + GORM)"]
        API["Routes & Middleware\n(CORS / JWT / RBAC)"]
        API --> Auth["Auth Controller\n(RSA-2048 + bcrypt + JWT)"]
        API --> Domain["Domain Controllers\n(School / Class / Student / Log / Stats)"]
    end

    Domain --> DB[("PostgreSQL")]
    Domain -->|학교 정보 검색·적재| NEIS["NEIS 교육정보 개방포털 API"]
```

## 2. 구성 요소별 역할

| 구성 요소 | 위치 | 기술 스택 | 주요 역할 |
|---|---|---|---|
| **Backend API** | `backend-go/` | Go 1.25, Gin, GORM, PostgreSQL | 인증/인가, 학교·반·학생·출석·기록·통계 REST API, 엑셀 대량 처리, NEIS 연동 |
| **Web Frontend** | `frontend-react/` | React 19, TypeScript, Vite, React Router | 강사용 반응형 웹 대시보드, 출석 체크, 기록 시트, 기간별 통계 시각화 (Vercel 배포) |
| **Mobile Frontend** | `frontend/` | Flutter (Dart), Material 3 | 모바일 환경 로그인, 학교·반 관리 클라이언트 |
| **Database** | PostgreSQL | GORM AutoMigrate | 사용자, 학교, 반, 학생, 보호자, 종목, 출석, 기록 데이터 저장 |

## 3. 인증 및 보안 흐름 (RSA + bcrypt + JWT)

비밀번호가 네트워크 구간에서 평문으로 노출되지 않도록 전송 암호화(RSA)와 저장 해싱(bcrypt), 세션 인증(JWT)을 분리해 구성했습니다.

```mermaid
sequenceDiagram
    participant Client as Client (React / Flutter)
    participant Server as Go API Server
    participant DB as PostgreSQL

    Note over Server: 서버 시작 시 메모리에 2048-bit RSA 키쌍 생성

    Client->>Server: GET /api/auth/public-key
    Server-->>Client: RSA 공개키 (PEM)

    Note over Client: 사용자 비밀번호를 RSA 공개키로 암호화 (Base64)

    Client->>Server: POST /api/auth/login (loginId, encryptedPassword)
    Note over Server: RSA 개인키로 복호화
    Server->>DB: login_id 기준 사용자 조회
    DB-->>Server: 사용자 정보 (bcrypt 해시 포함)
    Note over Server: bcrypt.CompareHashAndPassword 검증
    Server-->>Client: JWT Access Token + User 정보

    Client->>Server: GET /api/v1/... (Authorization: Bearer <JWT>)
    Note over Server: AuthRequired / AdminRequired 미들웨어 검증
    Server-->>Client: 보호 리소스 응답
```

### 보안 설계 포인트
- **전송 구간 보호**: 클라이언트는 매 로그인·회원가입·비밀번호 변경 요청 시 서버 공개키로 비밀번호를 암호화하여 전송합니다.
- **메모리 기반 RSA 키 관리**: 개인키는 파일이나 DB에 저장하지 않고 서버 시작 시 메모리에만 생성합니다.
- **단방향 해시 저장**: 비밀번호는 `bcrypt` 해시로만 DB에 저장됩니다.
- **역할 기반 접근 제어(RBAC)**: JWT 미들웨어(`AuthRequired`)와 관리자 미들웨어(`AdminRequired`)로 `ADMIN` / `TEACHER` / `USER` 권한을 분리합니다.

## 4. 백엔드 패키지 구조

도메인 단위로 컨트롤러와 DTO를 분리하고, 공통 설정·모델·미들웨어·유틸리티를 독립 패키지로 구성했습니다.

```text
backend-go/
├── main.go                 # 서버 진입점, AutoMigrate, 기본 종목 시드, CORS 설정
├── config/                 # PostgreSQL 연결 설정
├── middleware/             # JWT 인증 및 관리자 권한 검증 미들웨어
├── models/                 # GORM 도메인 모델 (12개 테이블)
├── routes/                 # API 라우트 등록
├── utils/                  # 공통 응답 포맷, JWT, RSA 암복호화
├── auth/                   # 인증(회원가입, 로그인, 공개키, 비밀번호 변경)
├── school/                 # 학교 관리, 내 학교, 학교급 설정, NEIS 연동
├── class/                  # 반 CRUD 및 자동 반 이름 생성
├── student/                # 학생·보호자 CRUD, 엑셀/CSV 대량 등록, 양식 다운로드
├── jump_rope_type/         # 줄넘기 종목 CRUD
└── student_log/            # 출석부, 일자·종목별 기록 시트, 반/학생 통계 집계
```

## 5. 주요 설계 결정

- **학생 개인정보와 학기별 소속 분리**: 학년·반이 바뀌어도 학생의 고유 정보와 과거 기록 이력이 유지되도록 `Students`(인적사항)와 `StudentInfo`(학기·반별 소속)를 분리했습니다.
- **논리적 외래키 정책**: DB 레벨 `FOREIGN KEY` 제약 대신 인덱스된 ID 컬럼과 애플리케이션 트랜잭션 검증으로 유연한 삭제와 이력 관리를 지원합니다.
- **통계 집계 기준 명확화**: 반·학생 통계는 선택한 기간(`start_date`~`end_date`)과 종목(`jump_rope_type_id`) 기준으로 실제 기록(`student_logs`)이 존재하는 데이터만 집계하여, 결석이나 미입력 학생이 평균을 왜곡하지 않도록 설계했습니다.
