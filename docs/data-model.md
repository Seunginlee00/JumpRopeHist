# 데이터 모델 (ERD & 스키마)

JumpRopeHist는 PostgreSQL과 GORM(`AutoMigrate`)을 사용합니다. 모든 테이블은 `IDX`(PK)와 공통 타임스탬프(`CreatedAt`, `UpdatedAt`)를 포함하며, 참조 무결성은 애플리케이션 트랜잭션과 소유권 검증 로직으로 관리하는 **논리적 외래키(Logical FK)** 정책을 따릅니다.

## 전체 ERD

```mermaid
erDiagram
    Users {
        uint idx PK
        varchar user_role "ADMIN | TEACHER | USER"
        varchar login_id UK
        varchar name
        varchar password "bcrypt hash"
        varchar email
        varchar school_levels "표시 학교급 설정"
        datetime last_login_at
    }

    Schools {
        uint idx PK
        varchar name
        varchar address
        varchar external_provider "NEIS"
        varchar external_school_code
        varchar external_office_code
        varchar school_level "초/중/고"
        varchar office_name
    }

    UserSchools {
        uint idx PK
        uint user_id FK
        uint school_id FK
    }

    Classes {
        uint idx PK
        uint user_id FK
        uint school_id FK
        varchar class_name
        int grade
        varchar year
        varchar semester
    }

    Students {
        uint idx PK
        varchar name
        uint parent_id FK "nullable"
        varchar gender
        varchar student_phone
    }

    Parents {
        uint idx PK
        varchar parent_name
        varchar parent_phone
    }

    StudentParents {
        uint idx PK
        uint student_id FK
        uint parent_id FK
        varchar relationship
        boolean is_primary
    }

    StudentInfo {
        uint idx PK
        uint student_id FK
        uint class_id FK "nullable"
        int enrollment_order
        varchar year
        varchar semester
        int grade
        int class
        int student_no "nullable"
    }

    JumpRopeType {
        uint idx PK
        varchar type_name
        text type_description
        uint created_by
    }

    StudentLog {
        uint idx PK
        datetime report_date
        uint jump_rope_type_id FK
        uint student_info_id FK
        int type_count
    }

    StudentAttendance {
        uint idx PK
        uint class_id FK
        uint student_info_id FK
        datetime report_date
        boolean is_present
    }

    Lessons {
        uint idx PK
        uint user_id FK
        uint school_id FK
        int day_of_week
        datetime start_time
        datetime end_time
        varchar lesson_name
        boolean is_active
    }

    Users ||--o{ UserSchools : "담당 학교 선택"
    Schools ||--o{ UserSchools : "소속"
    Users ||--o{ Classes : "반 생성"
    Schools ||--o{ Classes : "소속 반"
    Users ||--o{ Lessons : "수업 담당"
    Schools ||--o{ Lessons : "수업 장소"
    Classes ||--o{ StudentInfo : "학기별 소속 학생"
    Students ||--o{ StudentInfo : "소속 이력"
    Students ||--o{ StudentParents : "보호자 연결"
    Parents ||--o{ StudentParents : "자녀 연결"
    StudentInfo ||--o{ StudentLog : "줄넘기 기록"
    JumpRopeType ||--o{ StudentLog : "기록 종목"
    Classes ||--o{ StudentAttendance : "출석 대상 반"
    StudentInfo ||--o{ StudentAttendance : "일자별 출석"
```

## 핵심 테이블 요약

| 테이블 | 모델 파일 | 역할 및 특징 |
|---|---|---|
| `users` | `models/users.go` | 강사·관리자 계정, 역할(`ADMIN`/`TEACHER`/`USER`), 개인별 표시 학교급(`school_levels`) |
| `schools` | `models/schools.go` | NEIS 공공데이터 기반 공용 학교 카탈로그(학교코드, 교육청, 학교급, 주소 등) |
| `user_schools` | `models/user_schools.go` | 강사와 담당 학교의 N:M 매핑 (`user_id`, `school_id` 복합 유니크 인덱스) |
| `classes` | `models/classes.go` | 강사가 학교별로 운영하는 반 정보(연도, 학기, 학년, 반 이름) |
| `students` | `models/students.go` | 학기·반 변경과 무관하게 유지되는 학생 고유 인적사항(이름, 성별, 연락처) |
| `student_infos` | `models/student_info.go` | 학생의 특정 학기·반 소속 스냅샷(`class_id`, 학년, 학기, 출석번호) |
| `parents` | `models/parents.go` | 보호자 이름 및 연락처 |
| `student_parents` | `models/student_parents.go` | 학생-보호자 다대다 매핑(관계, 대표 보호자 여부) |
| `jump_rope_types` | `models/jump_rope_type.go` | 줄넘기 종목 마스터(서버 시작 시 기본 5개 종목 자동 시드) |
| `student_logs` | `models/student_log.go` | 학생별·일자별·종목별 줄넘기 횟수 기록 |
| `student_attendances` | `models/student_attendance.go` | 반별·일자별 학생 출석 여부 |
| `lessons` | `models/lessons.go` | 요일/시간 기반 수업 스케줄 확장을 위한 테이블 |

## 기본 시드 데이터

서버 시작 시 `jump_rope_types` 테이블에 아래 5개 기본 종목이 없으면 자동 등록됩니다.

- 이단뛰기
- 번갈아 뛰기
- 오래 뛰기
- 한발 뛰기
- 앞뒤 뛰기
