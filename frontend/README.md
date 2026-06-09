# JumpRopeHist Frontend

Flutter 프론트엔드 작업 폴더입니다.

## 실행

백엔드를 먼저 실행한 뒤, 이 폴더에서 Chrome 기준으로 프론트를 실행합니다.

```powershell
cd D:\sources\JumpRopeHist\frontend
flutter pub get
flutter run -d chrome
```

전체 실행 순서는 [../docs/run.md](../docs/run.md)를 참고합니다.

## 자주 쓰는 명령

```powershell
flutter analyze
flutter test
flutter devices
```

## 작업 참고 문서

- 공통 작업 규칙: [../AGENTS.MD](../AGENTS.MD)
- 현재 상태와 다음 작업: [../docs/current-state.md](../docs/current-state.md)
- 화면 명세: [../docs/screen-spec.md](../docs/screen-spec.md)
- API 계약: [../docs/api-contract.md](../docs/api-contract.md)
- 프론트 임시 작업 메모: [nextwork.md](nextwork.md)

## 주의

- 현재 프론트는 백엔드 API를 `127.0.0.1:1010` 기준으로 호출하는 코드가 있습니다.
- 새 패키지를 추가할 때는 영향 범위를 먼저 확인합니다.
- 화면 작업 후 가능하면 `flutter analyze`를 실행합니다.
