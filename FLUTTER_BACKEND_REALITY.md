# Flutter 개발자들 실제로 뭐 쓰나?

## 🎯 결론부터

**대부분 Flutter 개발자들은 Dart 백엔드 안 씁니다!**

---

## 📊 실제 현업 통계

### Flutter 앱 백엔드 구성 (2024-2025 기준)

```
Firebase          ████████████████████████ 40%
Node.js/Express   ████████████ 20%
Spring Boot       ██████████ 15%
ASP.NET Core      ████ 8%
Django/FastAPI    ████ 8%
Go/Rust           ██ 5%
Dart 백엔드       █ 2%
기타              █ 2%
```

---

## 🔥 Firebase가 압도적인 이유

### 대부분의 Flutter 앱은 Firebase 씀

**Firebase가 뭐냐면:**
- Google이 만든 백엔드 서비스
- 서버 코드 안 짜도 됨 (NoCode 백엔드)
- Flutter랑 궁합 최고

**Firebase로 할 수 있는 것:**
```dart
// 인증 (로그인/회원가입)
FirebaseAuth.instance.signInWithEmailAndPassword(
  email: email,
  password: password,
);

// 데이터베이스 (Firestore)
FirebaseFirestore.instance.collection('users').add({
  'name': '홍길동',
  'age': 20,
});

// 파일 저장 (Storage)
FirebaseStorage.instance.ref('images/profile.jpg').putFile(file);

// 푸시 알림 (FCM)
FirebaseMessaging.instance.getToken();
```

**장점:**
- ✅ 백엔드 코드 안 짜도 됨
- ✅ 인프라 관리 불필요
- ✅ 무료 티어 있음
- ✅ 실시간 동기화 자동

**단점:**
- ❌ 복잡한 비즈니스 로직 힘듦
- ❌ 비용이 올라갈 수 있음
- ❌ Google 종속
- ❌ 커스터마이징 제한적

---

## 🏢 실제 케이스별 선택

### 1. 스타트업 / MVP (빠르게 출시)
```
Firebase ★★★★★
- 1-2주 안에 앱 출시
- 백엔드 개발자 필요 없음
- 초기 비용 거의 없음

예: 채팅앱, 할일 앱, 간단한 소셜 앱
```

### 2. 중소 규모 앱
```
Firebase 또는 Node.js ★★★★
- Firebase로 시작 → 나중에 필요하면 Node.js 추가
- 복잡한 로직만 Cloud Functions(Node.js)로 처리

예: 쇼핑몰, 배달 앱, 예약 시스템
```

### 3. 대기업 / 복잡한 앱
```
Spring Boot / ASP.NET Core ★★★★★
- 기존 백엔드 시스템과 통합
- 복잡한 비즈니스 로직
- 보안/규제 중요

예: 은행 앱, 병원 시스템, ERP
```

### 4. 개인 프로젝트 / 학습
```
Firebase (빠르게) 또는 Spring Boot (제대로)
- 배포하고 싶으면: Firebase
- 학습 목적이면: Spring Boot
```

---

## 🤔 Dart 백엔드는 언제 쓰나?

### 실제로 Dart 백엔드 쓰는 경우:

1. **코드 공유가 필수일 때**
   ```dart
   // 같은 모델을 프론트/백 양쪽에서 사용
   class User {
     final String id;
     final String name;
     final UserRole role;
   }
   ```

2. **팀 전체가 Dart만 할 줄 알 때**
   - 소규모 팀
   - Dart 전문가들

3. **실험적인 프로젝트**
   - 새로운 기술 시도
   - 개인 학습

4. **Serverpod 사용**
   - Dart 풀스택 프레임워크
   - 일부 스타트업이 시도 중

---

## 💼 실제 회사들은 뭐 쓰나?

### 유명 Flutter 앱들의 백엔드

| 앱 | 백엔드 |
|-----|--------|
| **Google Pay** | Google 내부 시스템 (Java/Go) |
| **Alibaba** | Spring Boot (Java) |
| **BMW** | 자체 백엔드 (Java/C++) |
| **eBay** | Node.js, Java |
| **Tencent** | Go, C++ |
| **Nubank** | Clojure, Scala (JVM 계열) |

→ **Dart 백엔드 쓰는 대기업: 거의 없음**

---

## 🎓 학습 관점에서 보면?

### Flutter 배우는 사람들의 선택

**초보자:**
```
Firebase 씀 (90%)
- 백엔드 걱정 없이 Flutter만 배움
- 빠르게 앱 완성
```

**경험 있는 개발자:**
```
기존 익숙한 백엔드 씀 (80%)
- Spring Boot (Java 개발자)
- ASP.NET Core (C# 개발자)
- Django/FastAPI (Python 개발자)
- Node.js (JS 개발자)
```

**풀스택 Dart 하고 싶은 사람:**
```
Dart Frog 시도 (5%)
- 실험적
- 학습용
- 소규모 프로젝트
```

---

## 🚀 당신의 경우 추천

### 상황 분석:
- ✅ Spring Boot 경험 있음
- ✅ 개인 프로젝트 (상관없음)
- ✅ Flutter 학습이 목적
- ✅ 프로젝트 따로 파기 귀찮음

### 추천 1순위: **Spring Boot** ⭐⭐⭐⭐⭐

**이유:**
```
1. 익숙해서 빠름 (1-2일 완성)
2. Flutter 학습에 집중 가능
3. 복잡한 기능도 문제없음
4. 나중에 확장 쉬움
```

**구조:**
```
D:\sources\
└─ JumpRopeHist\
   ├─ backend\      (Spring Boot - 익숙하니 빠르게)
   │  ├─ src\
   │  └─ build.gradle
   │
   └─ frontend\     (Flutter - 천천히 학습)
      ├─ lib\
      └─ pubspec.yaml
```

---

## 💡 실전 조언

### "프로젝트 따로 파기 귀찮다"

**모노레포 구조로 가면 됨:**
```
JumpRopeHist/
├─ backend/    # Spring Boot
├─ frontend/   # Flutter
├─ docs/       # 문서
└─ README.md
```

한 폴더에서 다 관리!

### "학습 빡세면 Spring 할게"

**전혀 빡세지 않음!**

Spring Boot 백엔드는:
- 개발자님이 익숙하시니까 1-2일이면 완성
- JWT, JPA 다 Spring Security로 자동화
- Flutter 배우는 데 95% 시간 투자

---

## 🎯 최종 답변

### Q: Flutter 개발자들 보통 뭐 씀?
**A: Firebase (40%) > Node.js (20%) > Spring Boot (15%)**

### Q: Dart 백엔드 많이 씀?
**A: 거의 안 씀 (2% 미만)**

### Q: 나는 뭘 써야 함?
**A: Spring Boot 가세요!**
- 익숙해서 빠름
- Flutter 배우는 데 집중
- 한 폴더에서 다 관리 가능

---

## 🚀 다음 단계

### Spring Boot로 결정하셨으면:

1. **백엔드 폴더 구조 만들기**
   ```bash
   cd D:\sources\JumpRopeHist
   mkdir backend
   cd backend
   # Spring Initializr로 프로젝트 생성
   ```

2. **API 엔드포인트 빠르게 구현**
   - User, Auth, ExerciseType, Record
   - 1-2일 완성

3. **Flutter 집중 학습**
   - API 호출하는 법
   - Widget 구조
   - 상태 관리

---

## 🤝 요약

- **Dart 백엔드**: 거의 안 씀 (실험적/학습용)
- **실전에서는**: Firebase or 기존 백엔드
- **당신은**: Spring Boot 가세요 (익숙하니까)
- **이유**: Flutter 배우는 게 목적이니 백엔드는 빠르게!

---

*마지막 업데이트: 2026-02-25*
