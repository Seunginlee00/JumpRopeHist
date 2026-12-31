# JumpRopeHist Mobile Frontend (Flutter)

Go 백엔드(`../backend-go`)와 연동되는 Flutter 모바일 클라이언트입니다.

## 주요 구성

- `lib/screens/`: 로그인, 회원가입, 비밀번호 변경, 학교·반 목록 및 반 상세 화면
- `lib/services/`: RSA 공개키 암호화 기반 인증(`auth_service.dart`), 학교(`school_service.dart`), 반(`class_service.dart`) API 연동

## 로컬 실행

백엔드(`backend-go`)를 먼저 실행한 뒤 아래 명령으로 실행합니다.

```bash
flutter pub get
flutter run -d chrome
```

## 검증

```bash
flutter analyze
flutter test
```

전체 실행 가이드와 API 명세는 [../docs/run.md](../docs/run.md)와 [../docs/api-contract.md](../docs/api-contract.md)를 참고합니다.
