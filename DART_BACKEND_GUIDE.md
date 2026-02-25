# Dart 백엔드 + JWT 가이드

## ✅ Dart로 JWT 인증 구현 가능!

Dart 백엔드에서도 JWT, 비밀번호 해싱, 데이터베이스 연동 모두 가능합니다.

---

## 📦 필요한 패키지

### Dart Frog 백엔드 주요 패키지

```yaml
dependencies:
  dart_frog: ^2.0.0
  postgres: ^3.0.0        # PostgreSQL
  dart_jsonwebtoken: ^2.14.0  # JWT
  bcrypt: ^1.1.3          # 비밀번호 해싱
  uuid: ^4.3.3            # UUID 생성
  dotenv: ^4.2.0          # 환경변수
```

---

## 🔐 JWT 인증 구현 예시

### 1. JWT 생성 & 검증

```dart
import 'package:dart_jsonwebtoken/dart_jsonwebtoken.dart';

class JwtService {
  final String secretKey = 'your-secret-key-change-in-production';

  // JWT 토큰 생성
  String generateToken(String userId, String role) {
    final jwt = JWT({
      'userId': userId,
      'role': role,
      'iat': DateTime.now().millisecondsSinceEpoch ~/ 1000,
      'exp': DateTime.now().add(Duration(hours: 24)).millisecondsSinceEpoch ~/ 1000,
    });

    return jwt.sign(SecretKey(secretKey));
  }

  // JWT 토큰 검증
  Map<String, dynamic>? verifyToken(String token) {
    try {
      final jwt = JWT.verify(token, SecretKey(secretKey));
      return jwt.payload as Map<String, dynamic>;
    } catch (e) {
      return null; // 토큰 유효하지 않음
    }
  }
}
```

### 2. 비밀번호 해싱

```dart
import 'package:bcrypt/bcrypt.dart';

class PasswordService {
  // 비밀번호 해싱
  String hashPassword(String password) {
    return BCrypt.hashpw(password, BCrypt.gensalt());
  }

  // 비밀번호 검증
  bool verifyPassword(String password, String hashedPassword) {
    return BCrypt.checkpw(password, hashedPassword);
  }
}
```

### 3. PostgreSQL 연동

```dart
import 'package:postgres/postgres.dart';

class Database {
  late PostgreSQLConnection connection;

  Future<void> connect() async {
    connection = PostgreSQLConnection(
      'localhost',
      5432,
      'jump_rope_db',
      username: 'postgres',
      password: 'your_password',
    );
    await connection.open();
  }

  // 유저 조회
  Future<Map<String, dynamic>?> findUserByName(String name) async {
    final results = await connection.query(
      'SELECT * FROM users WHERE name = @name',
      substitutionValues: {'name': name},
    );

    if (results.isEmpty) return null;

    final row = results.first;
    return {
      'id': row[0],
      'name': row[1],
      'password': row[2],
      'role': row[3],
    };
  }

  // 유저 생성
  Future<void> createUser(String id, String name, String hashedPassword, String role) async {
    await connection.query(
      'INSERT INTO users (id, name, password, role) VALUES (@id, @name, @password, @role)',
      substitutionValues: {
        'id': id,
        'name': name,
        'password': hashedPassword,
        'role': role,
      },
    );
  }
}
```

---

## 🛣️ Dart Frog API 라우팅 예시

### 프로젝트 구조
```
backend/
├─ routes/
│  ├─ api/
│  │  ├─ auth/
│  │  │  ├─ login.dart        # POST /api/auth/login
│  │  │  └─ register.dart     # POST /api/auth/register
│  │  ├─ admin/
│  │  │  └─ exercise-types.dart  # GET/POST /api/admin/exercise-types
│  │  └─ user/
│  │     └─ records.dart       # GET/POST /api/user/records
│  └─ _middleware.dart         # JWT 검증 미들웨어
├─ lib/
│  ├─ services/
│  │  ├─ jwt_service.dart
│  │  ├─ password_service.dart
│  │  └─ database.dart
│  └─ models/
│     ├─ user.dart
│     └─ exercise_type.dart
└─ pubspec.yaml
```

### 로그인 엔드포인트

**routes/api/auth/login.dart**
```dart
import 'package:dart_frog/dart_frog.dart';
import 'dart:convert';

Future<Response> onRequest(RequestContext context) async {
  if (context.request.method != HttpMethod.post) {
    return Response(statusCode: 405);
  }

  final body = await context.request.body();
  final data = jsonDecode(body) as Map<String, dynamic>;

  final name = data['name'] as String?;
  final password = data['password'] as String?;

  if (name == null || password == null) {
    return Response.json(
      body: {'error': 'Name and password required'},
      statusCode: 400,
    );
  }

  // 서비스 가져오기 (미들웨어에서 주입)
  final db = context.read<Database>();
  final passwordService = context.read<PasswordService>();
  final jwtService = context.read<JwtService>();

  // 유저 조회
  final user = await db.findUserByName(name);
  if (user == null) {
    return Response.json(
      body: {'error': 'Invalid credentials'},
      statusCode: 401,
    );
  }

  // 비밀번호 검증
  if (!passwordService.verifyPassword(password, user['password'])) {
    return Response.json(
      body: {'error': 'Invalid credentials'},
      statusCode: 401,
    );
  }

  // JWT 생성
  final token = jwtService.generateToken(user['id'], user['role']);

  return Response.json(body: {
    'token': token,
    'user': {
      'id': user['id'],
      'name': user['name'],
      'role': user['role'],
    },
  });
}
```

### JWT 검증 미들웨어

**routes/_middleware.dart**
```dart
import 'package:dart_frog/dart_frog.dart';

Handler middleware(Handler handler) {
  return (context) async {
    // 서비스 주입
    final db = Database();
    await db.connect();

    final jwtService = JwtService();
    final passwordService = PasswordService();

    context = context
        .provide<Database>(() => db)
        .provide<JwtService>(() => jwtService)
        .provide<PasswordService>(() => passwordService);

    // JWT 검증이 필요한 경로
    final path = context.request.uri.path;
    if (path.startsWith('/api/admin') || path.startsWith('/api/user')) {
      final authHeader = context.request.headers['Authorization'];

      if (authHeader == null || !authHeader.startsWith('Bearer ')) {
        return Response.json(
          body: {'error': 'Unauthorized'},
          statusCode: 401,
        );
      }

      final token = authHeader.substring(7);
      final payload = jwtService.verifyToken(token);

      if (payload == null) {
        return Response.json(
          body: {'error': 'Invalid token'},
          statusCode: 401,
        );
      }

      // 유저 정보를 context에 추가
      context = context.provide<Map<String, dynamic>>(() => payload);
    }

    return handler(context);
  };
}
```

---

## 🏗️ 데이터베이스 스키마

```sql
-- users 테이블
CREATE TABLE users (
  id UUID PRIMARY KEY,
  name VARCHAR(100) UNIQUE NOT NULL,
  password VARCHAR(255) NOT NULL,
  role VARCHAR(20) NOT NULL CHECK (role IN ('admin', 'user')),
  admin_id UUID REFERENCES users(id),
  created_at TIMESTAMP DEFAULT NOW()
);

-- exercise_types 테이블
CREATE TABLE exercise_types (
  id UUID PRIMARY KEY,
  admin_id UUID NOT NULL REFERENCES users(id),
  name VARCHAR(100) NOT NULL,
  description TEXT,
  created_at TIMESTAMP DEFAULT NOW()
);

-- records 테이블
CREATE TABLE records (
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users(id),
  exercise_type_id UUID NOT NULL REFERENCES exercise_types(id),
  count INTEGER NOT NULL,
  date DATE NOT NULL,
  created_at TIMESTAMP DEFAULT NOW()
);
```

---

## 🚀 Dart Frog 시작하기

### 1. Dart Frog CLI 설치
```bash
dart pub global activate dart_frog_cli
```

### 2. 프로젝트 생성
```bash
dart_frog create backend
cd backend
```

### 3. 의존성 추가
```bash
dart pub add postgres dart_jsonwebtoken bcrypt uuid dotenv
```

### 4. 개발 서버 실행
```bash
dart_frog dev
```

서버가 http://localhost:8080 에서 실행됩니다!

---

## ⚖️ Spring Boot vs Dart Frog 비교

| 항목 | Spring Boot | Dart Frog |
|------|-------------|-----------|
| **언어** | Java/Kotlin | Dart |
| **학습 곡선** | 높음 | 낮음 (Flutter 개발자) |
| **JWT** | Spring Security | dart_jsonwebtoken |
| **ORM** | JPA/Hibernate | 직접 쿼리 or drift |
| **에코시스템** | 매우 성숙 | 성장 중 |
| **배포** | JAR/Docker | Dart AOT/Docker |
| **성능** | 우수 | 우수 |
| **Hot Reload** | 제한적 | ✅ 지원 |

---

## 💡 최종 추천

### Dart Frog 선택 시 ✅
- Flutter만 배우고 싶다
- 풀스택 Dart로 통일
- 빠른 프로토타이핑
- 코드 공유 (모델 등)

### Spring Boot 선택 시 ✅
- Java/Kotlin 익숙함
- 엔터프라이즈급 기능 필요
- 성숙한 에코시스템 선호
- 팀에 백엔드 개발자 있음

---

## 🎯 결론

**둘 다 JWT, 인증, DB 연동 가능합니다!**

개발자시니까:
- **빠르게 시작**: Dart Frog (새로운 언어 배우는 재미)
- **안정적으로**: Spring Boot (익숙한 도구)

**제 추천**: Dart Frog로 시작해보고, 나중에 필요하면 Spring Boot로 마이그레이션!

---

*마지막 업데이트: 2026-02-25*
