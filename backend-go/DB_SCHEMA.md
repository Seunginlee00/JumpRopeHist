# 📊 JumpRopeHist DB 스키마 정리

## 전체 ERD

```mermaid
erDiagram
    Users {
        uint IDX PK
        varchar UserRole "ADMIN/TEACHER/USER"
        varchar LoginID "UK, NOT NULL"
        varchar Name "NOT NULL"
        varchar Password "NOT NULL"
        varchar Email
        datetime LastLoginAt
        datetime CreatedAt
        datetime UpdatedAt
    }

    Schools {
        uint IDX PK
        varchar Name "NOT NULL"
        varchar Address
        datetime CreatedAt
        datetime UpdatedAt
    }

    Lessons {
        uint IDX PK
        uint UserID "FK → Users (논리적)"
        uint SchoolID "FK → Schools (논리적)"
        int DayOfWeek "NOT NULL, 0=일~6=토"
        datetime StartTime "NOT NULL"
        datetime EndTime "NOT NULL"
        varchar LessonName "NOT NULL"
        boolean IsActive "NOT NULL, default true"
        datetime CreatedAt
        datetime UpdatedAt
    }

    Parents {
        uint IDX PK
        varchar ParentName "NOT NULL"
        varchar ParentPhone "NOT NULL"
        datetime CreatedAt
        datetime UpdatedAt
    }

    Students {
        uint IDX PK
        varchar Name "NOT NULL"
        uint ParentID "FK → Parents (논리적, nullable)"
        datetime CreatedAt
        datetime UpdatedAt
    }

    StudentInfo {
        uint IDX PK
        uint StudentID "FK → Students (논리적)"
        int EnrollmentOrder "NOT NULL"
        varchar Year "NOT NULL"
        varchar Semester "NOT NULL"
        int Grade "NOT NULL"
        int Class "NOT NULL"
        int StudentNo "nullable"
        datetime CreatedAt
        datetime UpdatedAt
    }

    JumpRopeType {
        uint IDX PK
        varchar TypeName "NOT NULL"
        text TypeDescription
        datetime CreatedAt
        datetime UpdatedAt
    }

    StudentLog {
        uint IDX PK
        datetime ReportDate "NOT NULL"
        uint JumpRopeTypeID "FK → JumpRopeType (논리적)"
        uint StudentInfoID "FK → StudentInfo (논리적)"
        int TypeCount "NOT NULL"
        datetime CreatedAt
        datetime UpdatedAt
    }

    Users ||--o{ Lessons : "담당 (UserID)"
    Schools ||--o{ Lessons : "소속 (SchoolID)"
    Parents ||--o{ Students : "보호자 (ParentID)"
    Students ||--o{ StudentInfo : "학기별 정보 (StudentID)"
    StudentInfo ||--o{ StudentLog : "기록 (StudentInfoID)"
    JumpRopeType ||--o{ StudentLog : "종목 (JumpRopeTypeID)"
```

---

## 테이블 관계 흐름

```
Users ──┐
        ├──→ Lessons
Schools ┘

Parents ──→ Students ──→ StudentInfo ──→ StudentLog ←── JumpRopeType
```

**상세 흐름:**
```
Users(선생님) ─── UserID ───→ Lessons(수업)
Schools(학교) ─── SchoolID ──→ Lessons(수업)

Parents(학부모) ─── ParentID ──→ Students(학생)
                                    │
                                 StudentID
                                    ↓
                              StudentInfo(학기별 정보)
                                    │
                                StudentInfoID
                                    ↓
JumpRopeType(종목) ── JumpRopeTypeID ──→ StudentLog(기록)
```

---

## 테이블별 상세

### 1. Users (사용자)
| 컬럼 | 타입 | 제약조건 | 설명 |
|---|---|---|---|
| IDX | uint | PK | - |
| UserRole | varchar(20) | NOT NULL, default 'USER' | ADMIN / TEACHER / USER |
| LoginID | varchar | UNIQUE, NOT NULL | 로그인 ID |
| Name | varchar | NOT NULL | 이름 |
| Password | varchar | NOT NULL | 비밀번호 (bcrypt 해시) |
| Email | varchar | INDEX | 이메일 |
| LastLoginAt | datetime | nullable | 마지막 로그인 시간 |

---

### 2. Schools (학교)
| 컬럼 | 타입 | 제약조건 | 설명 |
|---|---|---|---|
| IDX | uint | PK | - |
| Name | varchar | NOT NULL | 학교명 |
| Address | varchar | - | 주소 |

---

### 3. Lessons (수업)
| 컬럼 | 타입 | 제약조건 | 설명 |
|---|---|---|---|
| IDX | uint | PK | - |
| UserID | uint | NOT NULL, INDEX | → Users.IDX (논리적 FK) |
| SchoolID | uint | NOT NULL, INDEX | → Schools.IDX (논리적 FK) |
| DayOfWeek | int | NOT NULL | 요일 (0=일, 1=월, ..., 6=토) |
| StartTime | datetime | NOT NULL | 수업 시작 시간 |
| EndTime | datetime | NOT NULL | 수업 종료 시간 |
| LessonName | varchar | NOT NULL | 수업명 |
| IsActive | boolean | NOT NULL, default true | 활성 여부 |

---

### 4. Parents (학부모)
| 컬럼 | 타입 | 제약조건 | 설명 |
|---|---|---|---|
| IDX | uint | PK | - |
| ParentName | varchar | NOT NULL | 학부모 이름 |
| ParentPhone | varchar | NOT NULL | 전화번호 |

---

### 5. Students (학생)
| 컬럼 | 타입 | 제약조건 | 설명 |
|---|---|---|---|
| IDX | uint | PK | - |
| Name | varchar | NOT NULL | 학생 이름 |
| ParentID | uint | INDEX, nullable | → Parents.IDX (논리적 FK) |

---

### 6. StudentInfo (학생 상세 - 학기별)
| 컬럼 | 타입 | 제약조건 | 설명 |
|---|---|---|---|
| IDX | uint | PK | - |
| StudentID | uint | NOT NULL, INDEX | → Students.IDX (논리적 FK) |
| EnrollmentOrder | int | NOT NULL | 등록 순서 |
| Year | varchar | NOT NULL | 연도 (예: "2026") |
| Semester | varchar | NOT NULL | 학기 (예: "1학기") |
| Grade | int | NOT NULL | 학년 |
| Class | int | NOT NULL | 반 |
| StudentNo | int | nullable | 번호 |

---

### 7. JumpRopeType (줄넘기 종목)
| 컬럼 | 타입 | 제약조건 | 설명 |
|---|---|---|---|
| IDX | uint | PK | - |
| TypeName | varchar | NOT NULL | 종목명 (예: "2단뛰기") |
| TypeDescription | text | - | 상세 설명 |

---

### 8. StudentLog (학생별 실력 기록)
| 컬럼 | 타입 | 제약조건 | 설명 |
|---|---|---|---|
| IDX | uint | PK | - |
| ReportDate | datetime | NOT NULL, INDEX | 기록일 |
| JumpRopeTypeID | uint | NOT NULL, INDEX | → JumpRopeType.IDX (논리적 FK) |
| StudentInfoID | uint | NOT NULL, INDEX | → StudentInfo.IDX (논리적 FK) |
| TypeCount | int | NOT NULL | 횟수 |

---

## FK 정책

> **논리적 FK만 사용** — DB 레벨의 실제 FOREIGN KEY 제약조건 없음
> - FK 컬럼(`uint`)은 존재하지만, GORM 관계 struct 없음
> - 삭제 시 CASCADE 없이 자유롭게 삭제 가능
> - 참조 무결성은 애플리케이션 레벨에서 관리

## 공통 필드 (BaseModel)

모든 테이블에 자동 포함:
| 컬럼 | 타입 | 설명 |
|---|---|---|
| CreatedAt | datetime | 생성일 (GORM 자동 설정) |
| UpdatedAt | datetime | 수정일 (GORM 자동 설정) |

> ⚠️ PK(`IDX`)는 BaseModel에 포함되지 않으며, 각 모델에서 직접 정의합니다.
