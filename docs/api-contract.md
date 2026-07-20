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
| POST | `/api/auth/change-password` | 로그인 ID 확인 후 비밀번호 변경 | 없음 |

로그인/회원가입 응답은 JWT 토큰과 사용자 정보를 포함합니다.

비밀번호 변경 요청은 로그인 ID와 RSA 공개키로 암호화한 새 비밀번호를 전송합니다.

```json
{
  "loginId": "user1",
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
  "class_name": "방과후 줄넘기반",
  "grade": 3,
  "year": "2026",
  "semester": "1"
}
```

`class_name`은 선택값입니다. 값을 보내면 그대로 저장하고, 생략하거나 빈 문자열을 보내면 서버가
`학교명 3학년 A반` 형식으로 자동 생성합니다. 같은 사용자·학교·학년에서 이미 자동 생성된 이름이
있으면 A, B, C 순서로 다음 사용 가능한 알파벳을 사용하며, Z 다음은 AA, AB 순서입니다.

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

## 학생과 보호자

학생의 개인 정보, 학기별 반 소속, 보호자 관계를 분리해 저장합니다.

- `Students`: 이름, 성별, 학생 연락처처럼 반이 바뀌어도 유지되는 개인 정보
- `StudentInfo`: `student_id`, `class_id`, 학생 번호와 학년도·학기·학년 스냅샷을 가진 반 소속 이력
- `Parents`: 보호자 이름과 연락처
- `StudentParents`: 학생과 보호자를 연결하며 관계와 대표 보호자 여부를 저장

| Method | Path | 목적 | 인증 |
|---|---|---|---|
| GET | `/api/v1/students?class_id={id}` | 내 반의 학생 목록 조회 | 필요 |
| POST | `/api/v1/students` | 학생 한 명 등록 | 필요 |
| POST | `/api/v1/students/upload-excel` | 선택한 반에 CSV/XLSX 대량 등록 | 필요 |
| GET | `/api/v1/students/template` | XLSX 등록 양식 다운로드 | 필요 |

학생 등록 요청 예시:

```json
{
  "class_id": 1,
  "name": "홍길동",
  "gender": "남",
  "student_no": 1,
  "student_phone": "010-0000-0000",
  "parent_name": "홍보호자",
  "parent_phone": "010-1234-5678",
  "parent_relationship": "부"
}
```

대량 등록 양식의 열 순서는 `이름, 성별, 학생번호, 학생연락처, 보호자이름, 보호자연락처, 관계`입니다.
학년·학기·반은 양식에 적지 않고, 현재 선택한 반의 정보로 자동 저장합니다.

## 학교급 표시 설정

| Method | Path | 목적 | 인증 |
|---|---|---|---|
| GET | `/api/v1/settings/school-levels` | 현재 표시 학교급 조회 | 필요 |
| PUT | `/api/v1/settings/school-levels` | 초등학교·중학교·고등학교 표시 범위 저장 | 필요 |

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

## 통계

통계 API는 선택한 반, 줄넘기 종목, 기간을 기준으로 `student_logs`를 집계합니다. 결석 또는 횟수가 입력되지 않은 학생은 기록 집계에서 제외합니다.

| Method | Path | 목적 | 인증 |
|---|---|---|---|
| GET | `/api/v1/statistics/class` | 반 전체 통계와 학생별 요약 조회 | 필요 |
| GET | `/api/v1/statistics/student` | 특정 학생의 기간별 통계 조회 | 필요 |

공통 쿼리: `class_id`, `jump_rope_type_id`, `start_date`, `end_date` (`YYYY-MM-DD`)

학생 개별 조회에는 `student_info_id`를 추가합니다. 반 전체 응답은 반 평균, 최고 기록, 기록 학생 수, 날짜별 평균 추이와 모든 학생의 요약을 포함합니다. 학생 개별 응답은 선택 학생의 최고·평균·최근 기록·첫 기록 대비 변화와 날짜별 추이를 포함합니다.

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
