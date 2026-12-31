# API 명세

백엔드 REST API는 `backend-go/routes/routes.go` 기준으로 구성되어 있습니다.

## 공통 규칙

- **Base URL (로컬 기본값)**: `http://localhost:1010`
- **인증 헤더**: `/api/v1/*` 하위 모든 엔드포인트는 `Authorization: Bearer <JWT>` 헤더가 필요합니다.
- **권한 구분**: 관리자 전용 API는 `ADMIN` 역할이 필요합니다.
- **날짜 형식**: 쿼리 및 요청 바디 날짜는 `YYYY-MM-DD` 형식을 사용합니다.

### 표준 응답 형식 (`utils.ApiResponse`)

```json
{
  "success": true,
  "code": 200,
  "message": "조회 성공",
  "data": {}
}
```

에러 발생 시:

```json
{
  "success": false,
  "code": 400,
  "message": "잘못된 요청",
  "error": "상세 오류 메시지"
}
```

---

## 1. 헬스 체크 & 인증 (`/api/auth`)

| Method | Endpoint | 설명 | 인증 |
|---|---|---|---|
| `GET` | `/health` | 서버 상태 확인 | 불필요 |
| `GET` | `/api/auth/public-key` | 비밀번호 암호화용 RSA 공개키(PEM) 조회 | 불필요 |
| `POST` | `/api/auth/encrypt` | 개발/테스트용 평문 RSA 암호화 | 불필요 |
| `POST` | `/api/auth/register` | 회원가입 (RSA 암호화 비밀번호 수신) | 불필요 |
| `POST` | `/api/auth/login` | 로그인 및 JWT 발급 | 불필요 |
| `POST` | `/api/auth/change-password` | 로그인 ID 확인 후 비밀번호 변경 | 불필요 |

---

## 2. 학교 & 학교급 설정 (`/api/v1`)

| Method | Endpoint | 설명 | 인증 / 권한 |
|---|---|---|---|
| `GET` | `/api/v1/school-search?keyword={검색어}` | NEIS API 실시간 학교 검색 (2자 이상) | JWT |
| `GET` | `/api/v1/schools?keyword={검색어}` | DB 저장 학교 목록 조회 및 검색 | JWT |
| `GET` | `/api/v1/schools/:id` | 학교 단건 조회 | JWT |
| `POST` | `/api/v1/schools/import-neis?office_code=B10` | 교육청 코드 기준 NEIS 학교 데이터 일괄 적재 | JWT + Admin |
| `POST` | `/api/v1/schools` | 학교 수동 등록 | JWT + Admin |
| `PUT` | `/api/v1/schools/:id` | 학교 정보 수정 | JWT + Admin |
| `DELETE` | `/api/v1/schools/:id` | 학교 삭제 | JWT + Admin |
| `GET` | `/api/v1/my-schools` | 내 담당 학교 목록 조회 | JWT |
| `POST` | `/api/v1/my-schools` | 내 담당 학교 추가 (`school_id`) | JWT |
| `GET` | `/api/v1/settings/school-levels` | 사용자별 학교급 표시 필터 조회 | JWT |
| `PUT` | `/api/v1/settings/school-levels` | 사용자별 학교급 표시 필터 저장 | JWT |

---

## 3. 반 관리 (`/api/v1/classes`)

| Method | Endpoint | 설명 | 인증 |
|---|---|---|---|
| `GET` | `/api/v1/classes` | 로그인한 강사가 생성한 반 목록 조회 (학생 수 포함) | JWT |
| `GET` | `/api/v1/classes/:id` | 반 단건 조회 | JWT |
| `POST` | `/api/v1/classes` | 반 생성 (`class_name` 미입력 시 `학교명 N학년 A반` 형식 자동 생성) | JWT |
| `PUT` | `/api/v1/classes/:id` | 반 정보 수정 | JWT |
| `DELETE` | `/api/v1/classes/:id` | 반 삭제 | JWT |

---

## 4. 학생 & 보호자 관리 (`/api/v1/students`)

| Method | Endpoint | 설명 | 인증 |
|---|---|---|---|
| `GET` | `/api/v1/students?class_id={id}&page={n}&page_size={m}` | 반 소속 학생 목록 조회 (페이지네이션 지원) | JWT |
| `GET` | `/api/v1/students/:id` | 학생 상세 조회 | JWT |
| `POST` | `/api/v1/students` | 학생 단건 등록 (보호자 정보 동시 저장) | JWT |
| `POST` | `/api/v1/students/bulk` | 학생 JSON 배열 일괄 등록 | JWT |
| `POST` | `/api/v1/students/upload-excel` | CSV/XLSX 파일 기반 학생 대량 등록 | JWT |
| `GET` | `/api/v1/students/template` | 학생 대량 등록용 XLSX 양식 다운로드 | JWT |
| `PUT` | `/api/v1/students/:id` | 학생 및 보호자 정보 수정 | JWT |
| `DELETE` | `/api/v1/students/:id` | 학생 삭제 | JWT |

---

## 5. 줄넘기 종목 (`/api/v1/jump-rope-types`)

| Method | Endpoint | 설명 | 인증 / 권한 |
|---|---|---|---|
| `GET` | `/api/v1/jump-rope-types` | 전체 줄넘기 종목 조회 | JWT |
| `GET` | `/api/v1/jump-rope-types/:id` | 종목 단건 조회 | JWT |
| `POST` | `/api/v1/jump-rope-types` | 종목 생성 | JWT + Admin |
| `PUT` | `/api/v1/jump-rope-types/:id` | 종목 수정 | JWT + Admin |
| `DELETE` | `/api/v1/jump-rope-types/:id` | 종목 삭제 | JWT + Admin |

---

## 6. 출석부 & 줄넘기 기록 (`/api/v1/attendances`, `/api/v1/student-logs`)

| Method | Endpoint | 설명 | 인증 |
|---|---|---|---|
| `GET` | `/api/v1/attendances?class_id={id}&report_date={YYYY-MM-DD}` | 반·일자별 출석부 조회 | JWT |
| `PUT` | `/api/v1/attendances/bulk` | 반·일자별 출석 일괄 저장 | JWT |
| `GET` | `/api/v1/student-logs?class_id={id}&report_date={YYYY-MM-DD}&jump_rope_type_id={id}` | 반·일자·종목별 기록 시트 조회 | JWT |
| `PUT` | `/api/v1/student-logs/bulk` | 반·일자·종목별 기록 및 출석 일괄 저장 | JWT |

---

## 7. 통계 (`/api/v1/statistics`)

| Method | Endpoint | 설명 | 인증 |
|---|---|---|---|
| `GET` | `/api/v1/statistics/class` | 반 전체 기간별 통계 (반 평균, 최고 기록, 일자별 추이, 학생별 요약) | JWT |
| `GET` | `/api/v1/statistics/student` | 특정 학생 기간별 통계 (최고·평균·최근 기록, 첫 기록 대비 변화량, 추이) | JWT |

- **공통 쿼리 파라미터**: `class_id`, `jump_rope_type_id`, `start_date`, `end_date`
- **학생 통계 추가 파라미터**: `student_info_id`
