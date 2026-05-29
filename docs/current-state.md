# 현재 상태와 다음 작업

이 문서는 만들다 만 상태와 다음 작업 진입점을 정리합니다.

## 현재 확인된 상태

- Go 백엔드 프로젝트 셋업 문서가 있습니다.
- 기존 `walkthrough.md` 기준으로 Go 백엔드 구조는 `config`, `models`, `handlers`, `middleware`, `routes`, `utils`로 나뉩니다.
- 기존 문서에는 `go build ./...`, `go vet ./...` 통과 기록이 있습니다.
- 프론트 문서에는 학교 선택/등록 후 반 생성 흐름을 작업하다가 중단된 기록이 있습니다.

## 매우 중요한 현재 이슈

작업 도중 `lib/screens/class_list_screen.dart`를 새 구조로 다시 작성하려고 기존 파일을 삭제한 직후 중단된 것으로 기록되어 있습니다.

따라서 다음 프론트 작업의 최우선 순위는 아래입니다.

1. `lib/screens/class_list_screen.dart` 존재 여부 확인
2. 없으면 복구 또는 새 구조로 재작성
3. `main.dart`의 `/classes` 라우트가 정상 빌드되는지 확인
4. `flutter analyze`로 컴파일 오류 제거

## 현재 프론트 작업 방향

### 학교 서비스

추가된 것으로 기록된 파일:

- `lib/services/school_service.dart`

역할:

- `SharedPreferences`에서 `jwt_token` 읽기
- `GET http://127.0.0.1:1010/api/v1/schools` 호출
- `POST http://127.0.0.1:1010/api/v1/schools` 호출
- 응답의 `idx`, `name`, `address`를 프론트 모델에 매핑

### 반 서비스

수정된 것으로 기록된 파일:

- `lib/services/class_service.dart`

역할:

- 더미 반 목록 제거
- `GET /api/v1/classes` 호출
- `createClass` 추가
- Authorization 헤더에 JWT 포함

### 반 메인 화면

수정된 것으로 기록된 파일:

- `lib/screens/class_main_screen.dart`

역할:

- `grade + class` 조합 대신 `class_name` 우선 표시
- 학교 이름 표시 영역 추가

## 다음 프론트 작업

1. `ClassListScreen` 복구 및 홈 성격으로 개선
2. 학교 목록 로딩
3. 학교 선택 필터
4. 학교 수동 추가 다이얼로그
5. 반 추가 다이얼로그에 학교 선택 연결
6. 반 카드 표시 정리
7. `flutter analyze`
8. 가능하면 `flutter test`

## 백엔드 검토 필요

- 학교가 모든 사용자에게 공용인지, 사용자/강사별 소유인지 결정해야 합니다.
- 현재 `GET /api/v1/schools`가 전체 학교를 반환하는지, 사용자 소유 학교만 반환하는지 확인해야 합니다.
- 반 생성 시 `school_id`가 실제 존재하는 학교인지 검증하는 것이 좋습니다.
- 반 목록 응답에 `school_name`을 포함하면 Flutter 매핑이 단순해집니다.
- 학교 삭제는 연결된 반/학생/기록에 영향이 크므로 초기에는 만들지 않거나 숨기는 편이 안전합니다.

## 외부 학교 검색 확장 메모

현재는 학교명과 주소를 수동 입력합니다.
추후 다음지도/카카오맵 같은 검색 API를 붙이면 아래 흐름으로 확장할 수 있습니다.

1. 사용자가 학교명 검색
2. 외부 API에서 후보 목록 조회
3. 사용자가 학교 선택
4. 선택한 학교명과 주소를 `POST /api/v1/schools`로 저장
5. 저장된 학교를 선택 상태로 두고 반 생성 진행

추가 검토 항목:

- 지도 API 키 관리
- 앱/웹 양쪽에서 동작 가능한 호출 방식
- 학교 중복 등록 방지
- 동일 학교명 다른 주소 처리
- 사용자별 학교 소유/권한 구조
