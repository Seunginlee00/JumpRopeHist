# API 계약

이 문서는 Flutter 프론트엔드와 Go 백엔드가 공유해야 하는 API 기준입니다.

## 공통 규칙

- 보호 API는 `Authorization: Bearer {token}` 헤더를 사용합니다.
- 응답 ID는 현재 백엔드 기준 `idx`가 사용될 수 있습니다.
- 프론트에서는 필요하면 `idx`를 `id`로 매핑할 수 있지만, API 계약은 문서에 명시해야 합니다.
- 날짜/시간 포맷은 구현 확인 후 ISO 8601 기준으로 통일하는 것을 권장합니다.

## 인증

| Method | Path | 목적 | 인증 |
|---|---|---|---|
| GET | `/api/auth/public-key` | RSA 공개키 조회 | 없음 |
| POST | `/api/auth/register` | 회원가입 | 없음 |
| POST | `/api/auth/login` | 로그인 | 없음 |
| POST | `/api/auth/change-password` | 현재 비밀번호 확인 후 비밀번호 변경 | 없음 |

로그인/회원가입 응답은 JWT 토큰과 사용자 정보를 포함합니다.

비밀번호 변경 요청은 현재 비밀번호와 새 비밀번호를 모두 RSA 공개키로 암호화해서 전송합니다.

```json
{
  "loginId": "user1",
  "currentPassword": "encrypted-current-password",
  "newPassword": "encrypted-new-password"
}
```

## 학교

| Method | Path | 목적 | 인증 |
|---|---|---|---|
| GET | `/api/v1/schools` | 학교 목록 조회 | 필요 |
| POST | `/api/v1/schools` | 학교 생성 | 필요 |

학교 생성 요청:

```json
{
  "name": "서울초등학교",
  "address": "서울시 ..."
}
```

학교 응답 예시:

```json
{
  "idx": 1,
  "name": "서울초등학교",
  "address": "서울시 ..."
}
```

## 반 또는 수업

프론트 현재 문서에는 `classes` API가 사용됩니다.
DB 문서에는 `Lessons`가 유사한 역할을 합니다.
구현 시 용어와 필드를 먼저 맞춰야 합니다.

| Method | Path | 목적 | 인증 |
|---|---|---|---|
| GET | `/api/v1/classes` | 내가 만든 반 목록 조회 | 필요 |
| POST | `/api/v1/classes` | 반 생성 | 필요 |

반 생성 요청:

```json
{
  "school_id": 1,
  "class_name": "3학년 2반",
  "grade": 3,
  "year": "2026",
  "semester": "1"
}
```

권장 반 응답:

```json
{
  "idx": 1,
  "school_id": 1,
  "school_name": "서울초등학교",
  "class_name": "3학년 2반",
  "grade": 3,
  "year": "2026",
  "semester": "1",
  "student_count": 0
}
```

현재 백엔드가 `school_name`을 반환하지 않으면 프론트에서 학교 목록과 `school_id`를 매칭합니다.

## 관리자 기능

기존 문서 기준 API입니다. 실제 구현과 다르면 백엔드 코드를 확인해 갱신해야 합니다.

| Method | Path | 목적 | 인증 |
|---|---|---|---|
| GET | `/api/admin/exercise-types` | 종목 목록 | Admin |
| POST | `/api/admin/exercise-types` | 종목 추가 | Admin |
| PUT | `/api/admin/exercise-types/:id` | 종목 수정 | Admin |
| DELETE | `/api/admin/exercise-types/:id` | 종목 삭제 | Admin |
| GET | `/api/admin/users` | 소속 유저 목록 | Admin |
| GET | `/api/admin/records` | 유저 기록 조회 | Admin |

## 사용자 기록 기능

| Method | Path | 목적 | 인증 |
|---|---|---|---|
| GET | `/api/user/exercise-types` | 종목 조회 | User |
| POST | `/api/user/records` | 기록 입력 | User |
| GET | `/api/user/records` | 내 기록 조회 | User |
| GET | `/api/user/records/:date` | 날짜별 기록 조회 | User |

## 에러 형식

권장 에러 응답:

```json
{
  "error": "ERROR_CODE",
  "message": "사람이 읽을 수 있는 메시지",
  "details": {}
}
```

## 호환성 규칙

- 응답 필드 추가는 가능하지만, 기존 필드 제거/이름 변경은 프론트 영향 확인 후 진행합니다.
- API 경로 변경은 Flutter 서비스 레이어와 함께 수정합니다.
- 통계/결과통지서 API는 산식과 기준 기간을 응답에 포함하는 방향을 권장합니다.
