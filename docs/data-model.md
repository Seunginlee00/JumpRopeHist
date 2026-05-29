# 데이터 모델

이 문서는 현재 `backend-go/DB_SCHEMA.md`를 기준으로 프로젝트 도메인 모델을 정리한 정본입니다.

## 엔티티

| 엔티티 | 목적 | 현재 기준 |
|---|---|---|
| Users | 관리자/강사/사용자 계정 | `backend-go` GORM 모델 |
| Schools | 학교 정보 | 학교명, 주소 |
| Lessons | 사용자와 학교를 연결하는 수업/반 성격의 단위 | 현재 DB 문서 기준 |
| Parents | 보호자 정보 | 학생과 연결 |
| Students | 학생 기본 정보 | 이름, 보호자 |
| StudentInfo | 학생의 연도/학기/학년/반/번호 정보 | 학기별 상세 |
| JumpRopeType | 줄넘기 종목 | 예: 2단뛰기, 3단뛰기 |
| StudentLog | 학생별 줄넘기 기록 | 날짜, 종목, 횟수 |

## 관계

```text
Users -> Lessons
Schools -> Lessons

Parents -> Students -> StudentInfo -> StudentLog
JumpRopeType -> StudentLog
```

## 테이블 상세

### Users

| 필드 | 타입 | 필수 | 설명 |
|---|---|---|---|
| IDX | uint | 예 | PK |
| UserRole | varchar(20) | 예 | ADMIN / TEACHER / USER |
| LoginID | varchar | 예 | 로그인 ID, unique |
| Name | varchar | 예 | 이름 |
| Password | varchar | 예 | bcrypt 해시 |
| Email | varchar | 아니오 | 이메일 |
| LastLoginAt | datetime | 아니오 | 마지막 로그인 |

### Schools

| 필드 | 타입 | 필수 | 설명 |
|---|---|---|---|
| IDX | uint | 예 | PK |
| Name | varchar | 예 | 학교명 |
| Address | varchar | 아니오 | 주소 |

### Lessons

| 필드 | 타입 | 필수 | 설명 |
|---|---|---|---|
| IDX | uint | 예 | PK |
| UserID | uint | 예 | Users.IDX 논리적 FK |
| SchoolID | uint | 예 | Schools.IDX 논리적 FK |
| DayOfWeek | int | 예 | 0=일, 1=월, ..., 6=토 |
| StartTime | datetime | 예 | 수업 시작 |
| EndTime | datetime | 예 | 수업 종료 |
| LessonName | varchar | 예 | 수업명 |
| IsActive | boolean | 예 | 활성 여부 |

### Parents

| 필드 | 타입 | 필수 | 설명 |
|---|---|---|---|
| IDX | uint | 예 | PK |
| ParentName | varchar | 예 | 보호자 이름 |
| ParentPhone | varchar | 예 | 전화번호 |

### Students

| 필드 | 타입 | 필수 | 설명 |
|---|---|---|---|
| IDX | uint | 예 | PK |
| Name | varchar | 예 | 학생 이름 |
| ParentID | uint | 아니오 | Parents.IDX 논리적 FK |

### StudentInfo

| 필드 | 타입 | 필수 | 설명 |
|---|---|---|---|
| IDX | uint | 예 | PK |
| StudentID | uint | 예 | Students.IDX 논리적 FK |
| EnrollmentOrder | int | 예 | 등록 순서 |
| Year | varchar | 예 | 연도 |
| Semester | varchar | 예 | 학기 |
| Grade | int | 예 | 학년 |
| Class | int | 예 | 반 |
| StudentNo | int | 아니오 | 번호 |

### JumpRopeType

| 필드 | 타입 | 필수 | 설명 |
|---|---|---|---|
| IDX | uint | 예 | PK |
| TypeName | varchar | 예 | 종목명 |
| TypeDescription | text | 아니오 | 설명 |

### StudentLog

| 필드 | 타입 | 필수 | 설명 |
|---|---|---|---|
| IDX | uint | 예 | PK |
| ReportDate | datetime | 예 | 기록일 |
| JumpRopeTypeID | uint | 예 | JumpRopeType.IDX 논리적 FK |
| StudentInfoID | uint | 예 | StudentInfo.IDX 논리적 FK |
| TypeCount | int | 예 | 횟수 |

## 공통 필드

모든 테이블은 GORM 기준으로 아래 필드를 가집니다.

| 필드 | 타입 | 설명 |
|---|---|---|
| CreatedAt | datetime | 생성일 |
| UpdatedAt | datetime | 수정일 |

## FK 정책

현재 기준은 DB 레벨 실제 FOREIGN KEY를 만들지 않고 논리적 FK만 사용합니다.

- FK 컬럼은 존재합니다.
- DB CASCADE 삭제는 사용하지 않습니다.
- 참조 무결성은 애플리케이션 레벨에서 관리합니다.

이 정책은 삭제가 자유로운 대신 잘못된 참조가 생길 수 있습니다.
따라서 생성/수정/삭제 API에서 존재 여부와 연결 데이터를 검증해야 합니다.

## 확인 필요

- 프론트에서 말하는 `Class`와 DB의 `Lessons`를 같은 개념으로 볼지 결정해야 합니다.
- 학교가 사용자별 소유인지 전체 공용인지 결정해야 합니다.
- 결과통지서 산식을 저장할 별도 테이블이 필요한지 검토해야 합니다.
