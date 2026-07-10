# 반응형 프로토타입 작업 분리 계획

작성일: 2026-07-10

## 목표

완성형 모바일 앱을 바로 만들기보다, 엄마에게 보여줄 수 있는 **반응형 웹 프로토타입**을 먼저 만든다.

핵심 목표는 아래 3가지다.

- 학교를 검색해서 선택할 수 있다.
- 선택한 학교에 반을 추가할 수 있다.
- 반별 학생 기록 관리 화면으로 이어질 것처럼 보이는 흐름을 만든다.

## 전체 방향

현재 React/Vite 프론트와 Go 백엔드를 기준으로 진행한다.

- 프론트: `frontend-react`
- 백엔드: `backend-go`
- 학교 검색 외부 API: NEIS 교육정보 개방 포털 학교기본정보 API

초기 구현에서는 전국 학교 데이터를 미리 DB에 넣지 않는다.

사용자가 학교 추가 화면에서 학교명을 검색하면 백엔드가 NEIS API를 호출하고, 사용자가 선택한 학교만 내부 DB에 저장한다.

## 작업 분리 방식

두 작업은 동시에 진행할 수 있다.

다만 프론트와 백엔드가 맞춰야 하는 API 계약을 먼저 고정한다.

### 공통 API 계약

백엔드가 먼저 제공할 API:

```text
GET /api/v1/school-search?keyword=서울초
```

응답 예시:

```json
[
  {
    "provider": "NEIS",
    "school_code": "1234567",
    "office_code": "B10",
    "office_name": "서울특별시교육청",
    "name": "서울초등학교",
    "address": "서울특별시 ...",
    "school_level": "초등학교"
  }
]
```

선택한 학교 저장 API는 1차에서 둘 중 하나를 선택한다.

1. 최소 구현: 기존 `POST /api/v1/schools` 사용
2. 권장 구현: `POST /api/v1/schools/import` 추가

프로토타입 속도를 우선하면 1번으로 시작한다.
중복 방지와 운영성을 생각하면 2번까지 만든다.

## 백엔드 작업 지시서

### 수정 대상

- `backend-go/.env.example`
- `backend-go/routes/routes.go`
- `backend-go/school/controller/school.go`
- 필요하면 `backend-go/school/controller/school_search.go`
- `docs/api-contract.md`

### 할 일

- [ ] `NEIS_API_KEY` 환경변수 기준을 추가한다.
- [ ] `GET /api/v1/school-search?keyword=...` 라우트를 추가한다.
- [ ] 검색어가 2글자 미만이면 400 또는 빈 배열로 처리한다.
- [ ] 백엔드에서 NEIS `schoolInfo` API를 호출한다.
- [ ] NEIS 응답을 프론트용 후보 DTO로 매핑한다.
- [ ] 외부 API 실패 시 사람이 이해할 수 있는 오류 메시지를 반환한다.
- [ ] API 키가 없을 때의 오류를 명확히 처리한다.
- [ ] 가능하면 `POST /api/v1/schools/import`를 추가해 같은 NEIS 학교 중복 저장을 막는다.
- [ ] `docs/api-contract.md`에 학교 검색 API 계약을 추가한다.
- [ ] `go test` 또는 `go test ./...`로 확인한다.

### 주의

- NEIS API 키는 프론트로 내려주지 않는다.
- React에서 NEIS를 직접 호출하지 않는다.
- 앱 첫 화면에서 NEIS를 호출하지 않는다.
- 이미 저장된 학교 목록은 기존 `GET /api/v1/schools`를 사용한다.

## 프론트 작업 지시서

### 수정 대상

- `frontend-react/src/lib/api.ts`
- `frontend-react/src/types.ts`
- `frontend-react/src/App.tsx`
- `frontend-react/src/App.css`

### 할 일

- [ ] 학교 검색 후보 타입을 추가한다.
- [ ] `searchSchools(keyword)` API 함수를 추가한다.
- [ ] 학교 추가 UI를 검색 기반으로 바꾼다.
- [ ] 학교명 2글자 이상 입력 시 검색 버튼 또는 디바운스 검색을 붙인다.
- [ ] 검색 중, 결과 없음, 오류 상태를 표시한다.
- [ ] 후보 목록에 학교명, 주소, 학교급, 교육청명을 표시한다.
- [ ] 후보 선택 시 학교명과 주소 입력값을 자동으로 채운다.
- [ ] 저장은 기존 `createSchool(name, address)` 흐름을 우선 사용한다.
- [ ] 검색 실패 또는 결과 없음이면 수동 입력으로 저장할 수 있게 유지한다.
- [ ] 모바일/태블릿/데스크톱에서 깨지지 않게 반응형을 확인한다.
- [ ] `npm run build`로 확인한다.

### 프로토타입 UX 기준

- 첫 화면은 설명용 랜딩이 아니라 바로 “학교와 반” 관리 화면이어야 한다.
- 학교 추가 버튼을 누르면 바로 학교 검색/등록 흐름이 보여야 한다.
- 사용자가 막히지 않도록 수동 입력 fallback을 남긴다.
- 카드와 버튼은 너무 장식적으로 만들지 않고, 실제 관리 도구처럼 읽기 쉽게 만든다.

## 추천 진행 순서

1. 백엔드 Codex가 `GET /api/v1/school-search`를 먼저 만든다.
2. 프론트 Codex는 API 응답 예시를 기준으로 UI를 먼저 만든다.
3. 백엔드가 완성되면 프론트의 mock 없이 실제 API로 연결한다.
4. 마지막에 한 스레드에서 통합 확인을 한다.

## Codex에게 각각 줄 프롬프트

### 백엔드용

```text
docs/responsive-prototype-work-plan.md와 docs/school-search-strategy.md를 읽고, 백엔드 작업 지시서만 진행해주세요.
NEIS 학교 검색 API를 Go 백엔드에 추가하고 docs/api-contract.md도 갱신해주세요.
프론트 파일은 수정하지 마세요.
```

### 프론트용

```text
docs/responsive-prototype-work-plan.md를 읽고, 프론트 작업 지시서만 진행해주세요.
백엔드 API는 GET /api/v1/school-search?keyword=... 응답 예시를 기준으로 연결해주세요.
Go 백엔드 파일은 수정하지 마세요.
```

## 완료 기준

- 학교 추가 화면에서 학교명을 검색할 수 있다.
- 후보를 선택하면 학교명과 주소가 채워진다.
- 저장 후 학교 목록이 갱신된다.
- 외부 API가 실패해도 수동 입력으로 학교를 추가할 수 있다.
- 반응형 화면에서 주요 버튼과 텍스트가 겹치지 않는다.
