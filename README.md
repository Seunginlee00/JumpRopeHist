# JumpRopeHist

학생별 줄넘기 기록을 관리하고, 학교/반 단위 통계와 결과통지서에 정확한 수치를 제공하기 위한 앱입니다.

## 기술 스택

- Frontend: Flutter
- Backend: Go
- Database: PostgreSQL 계열을 기준으로 설계
- Target: 모바일 앱 중심, 웹 사용도 고려

## 핵심 개념

- 관리자와 사용자는 별도 페이지/권한으로 동작합니다.
- 한 사용자는 여러 학교를 담당할 수 있습니다.
- 한 학교에는 여러 반이 있을 수 있습니다.
- 학생별로 날짜, 줄넘기 종목, 횟수를 기록합니다.
- 통계와 결과통지서는 기록 원본과 계산 기준을 추적할 수 있어야 합니다.

## AI 개발 문서

AI 개발 도구는 먼저 아래 문서를 읽습니다.

1. `AGENTS.MD`
2. `CLAUDE.md`
3. `docs/PROJECT_BRIEF_FOR_AI.md`
4. `docs/PROJECT_PLAN.md`

상세 문서는 `docs/` 아래에 있습니다.

| 문서 | 역할 |
|---|---|
| `docs/requirements.md` | 기능/비기능 요구사항 |
| `docs/architecture.md` | Flutter/Go 시스템 구조 |
| `docs/data-model.md` | DB와 도메인 관계 |
| `docs/api-contract.md` | API 계약 |
| `docs/screen-spec.md` | 사용자/관리자 화면 |
| `docs/testing-strategy.md` | 검증 기준 |
| `docs/current-state.md` | 현재 상태와 다음 작업 |
| `docs/ai-agent-skill-guide.md` | Codex/Claude agent-skill 사용 기준 |

## 실행 참고

- Go 백엔드 명령은 `backend-go/GO_COMMANDS.md`를 참고합니다.
- 프론트엔드 현재 작업 메모는 `docs/current-state.md`를 우선 보고, 필요하면 `frontend/nextwork.md`를 추가로 확인합니다.
