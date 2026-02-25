# 줄넘기 기록 관리 앱 - 요구사항 명세서

## 📌 프로젝트 개요
애들(유저)의 줄넘기 운동 기록을 간편하게 관리하는 앱
- 관리자가 운동 종목을 설정
- 유저가 해당 종목으로 기록 입력
- 관리자마다 다른 설정 가능

---

## 👥 사용자 역할

### 1. 관리자 (Admin)
- 운동 종목 추가/수정/삭제 (예: 2단뛰기, 3단뛰기 등)
- 소속 유저 관리
- 유저별 기록 조회

### 2. 유저 (User)
- 관리자가 설정한 운동 종목 확인
- 날짜별로 기록 입력
- 자신의 기록 조회

---

## 🔑 핵심 요구사항

### 인증 (Authentication)
- [x] 이름 + 비밀번호 로그인
- [x] JWT 토큰 기반 인증
- [x] 관리자 / 유저 역할 구분

### 관리자 기능
- [x] 운동 종목 CRUD
  - 종목명 (예: "2단뛰기", "3단뛰기")
  - 종목 설명 (선택사항)
- [x] 관리자마다 독립적인 종목 설정
- [x] 소속 유저 목록 조회
- [x] 유저별 기록 통계 조회

### 유저 기능
- [x] 소속 관리자가 설정한 종목 목록 조회
- [x] 날짜별 기록 입력
  - 날짜 선택
  - 종목별 개수 입력
- [x] 본인 기록 조회 (날짜별, 종목별)

### 데이터 관리
- [x] 날짜별 기록 저장
- [x] 관리자-유저 관계 매핑
- [x] 관리자별 독립적인 종목 설정

---

## 🏗️ 기술 스택

### Frontend (Flutter)
```
Flutter 3.41.2
- Dart 3.11.0
- 플랫폼: Android, iOS
```

**주요 패키지:**
- `http` 또는 `dio`: API 통신
- `flutter_secure_storage`: JWT 토큰 저장
- `provider` 또는 `riverpod`: 상태 관리
- `intl`: 날짜 포맷팅

### Backend (Dart 서버)

**옵션 1: Dart Frog** ⭐ 추천
```
✅ Flutter 개발자에게 친숙한 구조
✅ 간단한 라우팅
✅ Hot reload 지원
```

**옵션 2: Shelf**
```
✅ 가볍고 유연함
⚠️ 수동 설정 필요
```

**옵션 3: Serverpod**
```
✅ Full-stack 프레임워크
✅ ORM, 인증 내장
⚠️ 러닝커브 있음
```

**데이터베이스:**
- PostgreSQL (추천) 또는 MySQL
- 또는 SQLite (간단한 프로토타입용)

---

## 📊 데이터 모델 (초안)

### User
```dart
{
  id: String (UUID)
  name: String
  password: String (hashed)
  role: "admin" | "user"
  adminId: String? (유저인 경우 소속 관리자 ID)
  createdAt: DateTime
}
```

### ExerciseType (운동 종목)
```dart
{
  id: String (UUID)
  adminId: String (관리자 ID)
  name: String (예: "2단뛰기")
  description: String?
  createdAt: DateTime
}
```

### Record (기록)
```dart
{
  id: String (UUID)
  userId: String
  exerciseTypeId: String
  count: int (개수)
  date: DateTime (기록 날짜)
  createdAt: DateTime (입력 시각)
}
```

---

## 🎨 화면 구조

```
┌─────────────────┐
│  로그인 화면     │
│  - 이름/비밀번호 │
└────────┬────────┘
         │
    ┌────┴────┐
    │         │
┌───▼──┐  ┌──▼────┐
│관리자│  │유  저 │
│ 홈   │  │  홈   │
└───┬──┘  └──┬────┘
    │         │
    │         ├─ 기록 입력
    │         ├─ 내 기록 조회
    │         └─ 프로필
    │
    ├─ 종목 관리
    ├─ 유저 관리
    └─ 통계 조회
```

---

## 🔐 API 엔드포인트 (예상)

### Authentication
```
POST /api/auth/login
POST /api/auth/register
POST /api/auth/refresh
```

### Admin APIs
```
GET    /api/admin/exercise-types
POST   /api/admin/exercise-types
PUT    /api/admin/exercise-types/:id
DELETE /api/admin/exercise-types/:id

GET    /api/admin/users
GET    /api/admin/records
```

### User APIs
```
GET    /api/user/exercise-types
POST   /api/user/records
GET    /api/user/records
GET    /api/user/records/:date
```

---

## 🚀 개발 단계

### Phase 1: 백엔드 기초
1. Dart Frog 프로젝트 생성
2. 데이터베이스 연결
3. User 모델 및 JWT 인증 구현
4. 기본 CRUD API 작성

### Phase 2: 프론트엔드 기초
1. Flutter 프로젝트 구조 설정
2. 로그인 화면 구현
3. API 연동 레이어 작성
4. 상태 관리 설정

### Phase 3: 핵심 기능
1. 관리자: 종목 관리 화면
2. 유저: 기록 입력 화면
3. 날짜별 기록 조회

### Phase 4: 고도화
1. 통계 기능
2. UI/UX 개선
3. 에러 핸들링
4. 테스트 작성

---

## 🤔 결정 필요 사항

### 1. 백엔드 선택
- [ ] Dart Frog (추천 - Flutter와 일관성)
- [ ] Node.js + Express (익숙하다면)
- [ ] 기타

### 2. 데이터베이스
- [ ] PostgreSQL (추천)
- [ ] MySQL
- [ ] SQLite (프로토타입)

### 3. 배포 방식
- [ ] 클라우드 (AWS, GCP, Azure)
- [ ] 로컬 서버
- [ ] Docker 컨테이너

### 4. 추가 기능
- [ ] 통계 차트
- [ ] 엑셀 내보내기
- [ ] 푸시 알림
- [ ] 프로필 사진

---

## 📝 다음 단계

1. **백엔드 선택 확정** → Dart Frog vs 다른 기술?
2. **데이터베이스 선택** → PostgreSQL 설치?
3. **개발 우선순위** → 백엔드 먼저? 프론트엔드 먼저?

---

*마지막 업데이트: 2026-02-25*
