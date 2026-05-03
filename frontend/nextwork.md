# 다음 작업: 반 생성 시 학교 선택 흐름 추가

## 목표

반을 만들 때 먼저 학교를 선택하고, 선택한 학교에 소속되는 반을 생성할 수 있게 한다.

현재 백엔드는 반 생성 API에서 `school_id`를 필수로 받도록 되어 있지만, 프론트 반 추가 화면에는 학교 선택 UI와 실제 반 생성 API 호출이 아직 없다.

## 현재 확인한 상태

### 프론트엔드

- 반 목록 화면: `lib/screens/class_list_screen.dart`
- 반 관련 서비스: `lib/services/class_service.dart`
- 현재 반 추가 다이얼로그에는 `year`, `semester`, `grade`, `class` 입력만 있다.
- 반 추가 버튼을 눌러도 실제 API 호출은 없고 `TODO` 후 `_loadClasses()`만 실행한다.
- `ClassService.getMyClasses()`도 실제 API가 아니라 더미 데이터를 반환한다.

### 백엔드

- 실제 백엔드 폴더: `../backend-go`
- 반 모델: `../backend-go/models/classes.go`
- 반 컨트롤러: `../backend-go/class/controller/class.go`
- 학교 컨트롤러: `../backend-go/school/controller/school.go`
- 라우팅: `../backend-go/routes/routes.go`

백엔드에는 이미 아래 API가 있다.

- `GET /api/v1/schools`: 학교 목록 조회
- `POST /api/v1/classes`: 반 생성
- `GET /api/v1/classes`: 내가 만든 반 목록 조회

`POST /api/v1/classes` 요청값:

```json
{
  "school_id": 1,
  "class_name": "3학년 2반",
  "grade": 3,
  "year": "2026",
  "semester": "1"
}
```

## 우선 수정할 일: 프론트엔드

### 1. 학교 조회 서비스 추가

새 파일 후보:

- `lib/services/school_service.dart`

해야 할 일:

- `SharedPreferences`에서 `jwt_token`을 읽는다.
- `GET http://127.0.0.1:1010/api/v1/schools`를 호출한다.
- 응답의 학교 목록을 `List<Map<String, dynamic>>` 형태나 별도 모델로 반환한다.
- 실패 시 빈 목록 또는 예외 처리 방식을 정한다.

주의:

- 새 패키지는 추가하지 않는다.
- 이미 `http` 패키지가 없으면 `pubspec.yaml` 확인 후, 추가 필요 여부를 먼저 확인해야 한다.

### 2. 반 생성 API 호출 추가

수정 파일:

- `lib/services/class_service.dart`

해야 할 일:

- `createClass` 메서드를 추가한다.
- `POST /api/v1/classes`로 아래 값을 전송한다.
  - `school_id`
  - `class_name`
  - `grade`
  - `year`
  - `semester`
- Authorization 헤더에 JWT 토큰을 포함한다.
- 성공/실패 여부를 화면에서 사용할 수 있게 반환한다.

예상 메서드 형태:

```dart
Future<bool> createClass({
  required int schoolId,
  required String className,
  required int grade,
  required String year,
  required String semester,
})
```

### 3. 반 추가 다이얼로그에 학교 선택 추가

수정 파일:

- `lib/screens/class_list_screen.dart`

해야 할 일:

- 화면 초기화 시 학교 목록도 함께 불러온다.
- 반 추가 다이얼로그 맨 위에 학교 선택 드롭다운을 추가한다.
- 학교를 선택하지 않으면 반 생성 버튼이 동작하지 않게 하거나 안내 메시지를 보여준다.
- 반 이름은 `grade`, `classNum`을 기준으로 생성한다.
  - 예: `3학년 2반`
- 생성 성공 후 다이얼로그를 닫고 `_loadClasses()`를 다시 호출한다.

주의:

- 현장 입력을 빠르게 하기 위해 UI는 복잡하게 만들지 않는다.
- 학교가 하나뿐이면 자동 선택하는 방식도 고려할 수 있다.
- 학교 목록이 비어 있으면 “먼저 학교를 등록해야 합니다” 안내가 필요하다.

### 4. 반 목록 더미 데이터 제거 또는 실제 API 연결

수정 파일:

- `lib/services/class_service.dart`

해야 할 일:

- `getMyClasses()`의 더미 데이터를 제거하고 `GET /api/v1/classes`를 호출한다.
- 백엔드 응답 필드가 프론트 표시 필드와 다르므로 매핑이 필요하다.

백엔드 예상 필드:

- `idx`
- `school_id`
- `class_name`
- `grade`
- `year`
- `semester`

현재 프론트 기대 필드:

- `id`
- `grade`
- `class`
- `studentCount`
- `year`
- `semester`

정리 필요:

- `class` 숫자 필드는 백엔드에 없다.
- 백엔드는 `class_name` 문자열을 사용한다.
- 프론트도 `class_name` 기준으로 표시하도록 바꾸는 편이 안전하다.

## 추가로 검토할 일: 백엔드

현재 기능 구현 자체는 프론트 수정만으로 시작할 수 있다. 다만 안정성을 위해 백엔드도 아래 보강을 검토해야 한다.

### 1. `school_id` 존재 여부 검증

수정 후보:

- `../backend-go/class/controller/class.go`

현재 `POST /api/v1/classes`는 `school_id`를 받지만 실제 학교가 존재하는지 확인하지 않는 것으로 보인다.

추가하면 좋은 검증:

- 요청받은 `school_id`로 학교가 존재하는지 확인
- 없으면 `400 Bad Request` 또는 `404 Not Found` 반환

### 2. 학교 소유권 또는 접근 범위 검토

현재 학교 목록은 로그인한 사용자 기준 필터가 없어 보인다.

검토할 점:

- 모든 강사가 모든 학교를 볼 수 있어도 되는지
- 강사별 학교 소유/권한 개념이 필요한지
- 필요하다면 `Schools` 모델에 `UserID`를 넣을지 또는 별도 연결 테이블을 둘지

이 부분은 데이터 구조에 영향이 있으므로 바로 수정하지 말고 요구사항을 먼저 확정해야 한다.

### 3. 반 목록 응답에 학교 이름 포함 여부

현재 반 목록 API는 `Classes`만 반환한다.

프론트에서 학교명을 함께 보여주려면 선택지는 두 가지다.

1. 프론트가 학교 목록과 반 목록을 각각 받아 `school_id`로 매칭한다.
2. 백엔드가 반 목록 응답에 `school_name`을 포함해서 내려준다.

초기 구현은 1번이 빠르고, 장기적으로는 2번이 화면 구현을 단순하게 만든다.

## 구현 순서 추천

1. `pubspec.yaml`에 `http` 의존성이 있는지 확인한다.
2. `school_service.dart`를 추가해서 학교 목록 조회를 구현한다.
3. `class_service.dart`에 실제 `GET /classes`, `POST /classes` 호출을 구현한다.
4. `class_list_screen.dart`에서 학교 목록 로딩과 학교 선택 드롭다운을 추가한다.
5. 반 카드 표시를 `class_name` 기준으로 정리한다.
6. `flutter analyze`를 실행한다.
7. 가능하면 `flutter test`를 실행한다.

## 검증할 내용

- 로그인 후 반 목록 화면 진입 가능 여부
- 학교 목록이 정상 표시되는지
- 학교 선택 없이 반 생성이 막히는지
- 학교 선택 후 반 생성 API가 성공하는지
- 생성 후 반 목록이 새로고침되는지
- 반 목록에서 `class_name`, `year`, `semester`가 깨지지 않고 표시되는지

## 아직 확정이 필요한 질문

- 학교는 누가 등록하는가?
- 강사는 모든 학교를 볼 수 있는가, 본인이 등록한 학교만 볼 수 있는가?
- 반 이름은 사용자가 직접 입력하는가, `학년 + 반`으로 자동 생성하는가?
- 백엔드의 `semester` 값은 `"1"`로 저장할지 `"1학기"`로 저장할지 통일이 필요하다.
- 기존 프론트 코드의 한글 문자가 깨져 있어 인코딩 정리가 필요한지 확인해야 한다.
