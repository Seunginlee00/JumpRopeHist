# `relation "classes" does not exist` 오류 해결 메모

작성일: 2026-06-09

## 오류

백엔드 로그:

```text
ERROR: relation "classes" does not exist (SQLSTATE 42P01)
SELECT * FROM "classes" WHERE user_id = 4
```

또는:

```text
ERROR: relation "classes" does not exist (SQLSTATE 42P01)
INSERT INTO "classes" (...) VALUES (...) RETURNING "idx"
```

## 의미

PostgreSQL 현재 DB에 `classes` 테이블이 없다는 뜻이다.

Go 코드에는 `models.Classes` 모델이 있고, `/api/v1/classes` API도 `classes` 테이블을 사용한다. 하지만 실제 연결된 DB에는 아직 `classes` 테이블이 생성되지 않았다.

## 현재 프로젝트의 마이그레이션 방식

이 프로젝트는 Prisma 같은 별도 마이그레이션 CLI를 쓰지 않는다.

현재 방식은 GORM `AutoMigrate`다.

위치:

```text
D:\sources\JumpRopeHist\backend-go\main.go
```

관련 코드:

```go
config.DB.AutoMigrate(
    &models.Users{},
    &models.Schools{},
    &models.Parents{},
    &models.Students{},
    &models.StudentInfo{},
    &models.JumpRopeType{},
    &models.Lessons{},
    &models.StudentLog{},
    &models.Classes{},
)
```

즉, 백엔드 서버를 시작할 때 GORM이 테이블을 자동 생성/갱신해야 한다.

## 바로 해볼 것

백엔드를 완전히 끄고 다시 실행한다.

```powershell
cd D:\sources\JumpRopeHist\backend-go
go run .
```

서버 시작 로그에서 아래 문구를 확인한다.

```text
✅ DB 연결 성공!
✅ 테이블 마이그레이션 완료!
```

그 다음 다시 프론트에서 반 목록/반 생성을 호출한다.

## 계속 오류가 나면 확인할 것

### 1. 실제 연결 DB 확인

`.env`의 DB 설정이 내가 보고 있는 DB와 같은지 확인한다.

```powershell
cd D:\sources\JumpRopeHist\backend-go
Get-Content .env
```

확인할 값:

```text
DB_HOST
DB_PORT
DB_USER
DB_NAME
```

`schools`는 생성되는데 `classes`만 없다면, 서버가 오래된 코드로 실행 중이거나 `AutoMigrate`가 실패했을 가능성이 크다.

### 2. PostgreSQL에서 테이블 목록 확인

psql을 쓸 수 있으면 아래처럼 확인한다.

```powershell
psql -h localhost -p 5432 -U postgres -d DB이름
```

접속 후:

```sql
\dt
```

또는:

```sql
SELECT table_name
FROM information_schema.tables
WHERE table_schema = 'public'
ORDER BY table_name;
```

`classes`가 목록에 없으면 테이블이 진짜 없는 상태다.

### 3. AutoMigrate 에러 체크 추가

현재 `main.go`가 `AutoMigrate` 실패를 제대로 확인하지 않으면, 마이그레이션이 실패해도 서버가 계속 뜰 수 있다.

아래처럼 바꾸는 것이 좋다.

```go
if err := config.DB.AutoMigrate(
    &models.Users{},
    &models.Schools{},
    &models.Parents{},
    &models.Students{},
    &models.StudentInfo{},
    &models.JumpRopeType{},
    &models.Lessons{},
    &models.StudentLog{},
    &models.Classes{},
).Error; err != nil {
    log.Fatal("❌ 테이블 마이그레이션 실패:", err)
}
```

이렇게 하면 `classes` 생성이 왜 실패하는지 서버 시작 시 바로 볼 수 있다.

## 임시 수동 해결 SQL

GORM 재시작으로 해결되지 않고, 당장 테스트만 해야 한다면 `classes` 테이블을 수동 생성할 수 있다.

```sql
CREATE TABLE classes (
    idx BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    user_id BIGINT NOT NULL,
    school_id BIGINT NOT NULL,
    class_name TEXT NOT NULL,
    grade INTEGER NOT NULL,
    year TEXT NOT NULL,
    semester TEXT NOT NULL
);

CREATE INDEX idx_classes_user_id ON classes(user_id);
CREATE INDEX idx_classes_school_id ON classes(school_id);
```

다만 수동 SQL은 임시 처방이다. 개인 프로젝트라도 앞으로 모델이 바뀔 수 있으므로, 기본 해결은 `AutoMigrate`가 제대로 실행되게 만드는 것이다.

## 추천 해결 순서

1. 백엔드 서버 완전 종료
2. `go run .`으로 재시작
3. 시작 로그에서 마이그레이션 완료 확인
4. DB 테이블 목록에서 `classes` 확인
5. 계속 없으면 `main.go`에 `AutoMigrate` 에러 체크 추가
6. 에러 메시지 보고 DB 권한, DB 이름, 모델 정의 확인

## 결론

이 오류는 Flutter 문제가 아니다.

백엔드가 바라보는 PostgreSQL DB에 `classes` 테이블이 없어서 발생한다. 현재 프로젝트는 GORM `AutoMigrate` 방식이므로, 우선 백엔드 재시작으로 마이그레이션을 다시 실행하고, 그래도 안 되면 `AutoMigrate` 에러 체크를 추가해서 실패 원인을 확인한다.
