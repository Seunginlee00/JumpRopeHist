# 아키텍처

## 개요

JumpRopeHist는 Flutter 프론트엔드와 Go 백엔드로 구성합니다.
사용자는 앱 또는 웹 형태의 Flutter UI에서 학교, 반, 학생, 줄넘기 기록을 관리하고, Go API 서버가 인증과 데이터 저장을 담당합니다.

```text
Flutter App/Web
  -> Go HTTP API
  -> Service/Handler Layer
  -> GORM Model Layer
  -> PostgreSQL
```

## 구성요소

| 구성요소 | 책임 | 위치 |
|---|---|---|
| Flutter frontend | 로그인, 학교/반/학생/기록/통계 화면 | `frontend/` |
| Go backend | API, 인증, 권한, 데이터 처리 | `backend-go/` |
| PostgreSQL | 사용자, 학교, 반, 학생, 기록 저장 | 외부 DB |
| AI docs | 요구사항/설계/계약/진행상태 문서 | `docs/` |

## 백엔드 현재 구조

현재 Go 백엔드는 아래 구조로 정리되어 있습니다.

```text
backend-go/
  main.go
  config/
  handlers/
  middleware/
  models/
  routes/
  utils/
```

주요 책임:

- `handlers/auth.go`: 로그인/회원가입
- `handlers/admin.go`: 관리자 기능
- `handlers/user.go`: 사용자 기능
- `middleware/auth.go`: JWT 인증과 권한 확인
- `models/`: GORM 모델
- `routes/routes.go`: 라우팅

## 인증 흐름

```text
사용자 로그인 요청
  -> Go 서버가 사용자 조회
  -> bcrypt 비밀번호 검증
  -> JWT 발급
  -> Flutter가 토큰 저장
  -> 보호 API 요청 시 Authorization 헤더 전송
```

기존 문서에는 RSA 공개키 기반 비밀번호 전송 보호 흐름도 정리되어 있습니다.
해당 흐름을 유지하거나 변경할 경우 프론트/백엔드 동시 영향이 있으므로 별도 승인 후 진행해야 합니다.

## 도메인 흐름

```text
User
  -> School
  -> Class/Lesson
  -> Student
  -> StudentInfo
  -> StudentLog
  -> Statistics/Report
```

현재 DB 문서 기준으로는 `Lessons`가 사용자와 학교를 연결하고, `StudentInfo`가 학생의 연도/학기/학년/반 정보를 담당합니다.
프론트 문서에는 `/api/v1/classes` 흐름이 있으므로 백엔드 모델명과 API 용어를 맞추는 작업이 필요합니다.

## 주요 결정

| 결정 | 이유 | 상태 |
|---|---|---|
| Flutter + Go 사용 | 앱 중심 UI와 가벼운 API 서버 구성 | 확정 |
| 학교/반 구조 지원 | 사용자가 여러 학교, 학교별 여러 반을 담당해야 함 | 확정 |
| 통계 수치 정확성 우선 | 결과통지서 수치 신뢰성이 핵심 가치 | 확정 |
| 외부 학교 검색 API는 후순위 | 현재는 수동 입력으로 먼저 기능 완성 | 확정 |
| 학교 소유 정책 | 공용/사용자별 소유 여부가 API와 권한에 영향 | 확인 필요 |

## 위험 요소

| 위험 | 영향 | 대응 |
|---|---|---|
| `Class`와 `Lesson` 용어 혼재 | 프론트/백엔드 계약 혼란 | API 계약 문서에서 기준 용어 확정 |
| 실제 FK 없음 | 참조 무결성 오류 가능 | 애플리케이션 레벨 검증 강화 |
| 결과통지서 산식 미정 | 통계 기능 재작업 가능 | 통계 산식 문서화 후 구현 |
| 학교 삭제 | 반/학생/기록 손상 가능 | 초기에는 삭제 기능 비노출 권장 |
