# 🔐 로그인 로직 (RSA + bcrypt + JWT)

## 전체 흐름도

```
📱 Flutter (클라이언트)                    🖥️ Go 서버 (백엔드)
━━━━━━━━━━━━━━━━━━━━                    ━━━━━━━━━━━━━━━━━━

[앱 시작]                                 [서버 시작]
   │                                        │
   │                                     RSA 키쌍 생성
   │                                     (공개키 + 개인키)
   │                                        │
   │  1. GET /api/auth/public-key           │
   │ ─────────────────────────────────────→ │
   │                                        │
   │  2. RSA 공개키 (PEM) 응답               │
   │ ←───────────────────────────────────── │
   │                                        │
   │  공개키 앱에 저장                        │
   │                                        │
```

---

## 회원가입 (Register)

```
📱 Flutter                               🖥️ Go 서버
━━━━━━━━                               ━━━━━━━━

유저 입력: "mypassword123"
   │
RSA 공개키로 암호화
   → "aG9sYWRvbX..."
   │
POST /api/auth/register ───────────────→ 수신: "aG9sYWRvbX..."
{ loginId: "user1",                        │
  name: "홍길동",                          RSA 개인키로 복호화
  password: "aG9sYWRvbX..." }              → "mypassword123"
                                           │
                                        bcrypt 해싱
                                           → "$2a$10$xYz..."
                                           │
                                        DB 저장 (bcrypt 해시만!)
                                           │
                                        JWT 토큰 생성
   │                                       │
   ← ──────────────────────────────────── 응답: { token, user }
```

---

## 로그인 (Login)

```
📱 Flutter                               🖥️ Go 서버
━━━━━━━━                               ━━━━━━━━

유저 입력: "mypassword123"
   │
RSA 공개키로 암호화
   → "aG9sYWRvbX..."
   │
POST /api/auth/login ──────────────────→ 수신: "aG9sYWRvbX..."
{ loginId: "user1",                        │
  password: "aG9sYWRvbX..." }           RSA 개인키로 복호화
                                           → "mypassword123"
                                           │
                                        DB에서 유저 조회 (loginId)
                                           │
                                        bcrypt.Compare(
                                          DB의 "$2a$10$xYz...",
                                          "mypassword123"
                                        )
                                           │
                                        ✅ 일치 → JWT 토큰 생성
                                        ❌ 불일치 → 401 에러
   │                                       │
   ← ──────────────────────────────────── 응답: { token, user }
```

---

## API 목록

| 메서드 | URL | 설명 | 인증 필요 |
|---|---|---|---|
| GET | `/api/auth/public-key` | RSA 공개키 반환 | ❌ |
| POST | `/api/auth/register` | 회원가입 | ❌ |
| POST | `/api/auth/login` | 로그인 | ❌ |

---

## DB 저장 구조

```
Users 테이블
├── idx            : 1
├── login_id       : "user1"
├── password       : "$2a$10$xYz..."  ← bcrypt 해시만 저장!
├── name           : "홍길동"
├── email          : "user@test.com"
├── user_role      : "USER"
└── last_login_at  : 2026-03-02 19:30:00
```

> ⚠️ RSA 관련 값은 DB에 저장하지 않음!
> RSA는 전송 구간 보호용이며, 키쌍은 서버 메모리에만 존재.

---

## 보안 포인트

1. **네트워크**: 평문이 절대 전송되지 않음 (RSA 암호화)
2. **DB 저장**: bcrypt 단방향 해시 (복호화 불가)
3. **인증**: JWT 토큰 (24시간 유효)
4. **서버 재시작**: RSA 키쌍이 새로 생성됨 (이전 키로 암호화한 값은 사용 불가 → Flutter에서 공개키 재요청 필요)
