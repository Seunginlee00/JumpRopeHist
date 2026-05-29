# CLAUDE.md

Claude Code가 이 프로젝트에서 가장 먼저 참고할 작업 지침입니다.
세부 요구사항은 루트에 길게 두지 않고 `docs/`에서 필요한 문서만 추가로 읽습니다.

## 읽기 순서

1. `AGENTS.MD`
2. `CLAUDE.md`
3. `README.md`
4. `docs/PROJECT_BRIEF_FOR_AI.md`
5. `docs/PROJECT_PLAN.md`

## 프로젝트 요약

JumpRopeHist는 학생별 줄넘기 개수를 기록하고 통계, 성장 추이, 결과통지서에 정확한 수치로 표현하기 위한 앱입니다.
프론트엔드는 Flutter, 백엔드는 Go를 사용합니다. 모바일 앱을 기본으로 하되 웹에서도 운영 가능한 구조를 지향합니다.

## 작업별 문서

| 작업 | 문서 |
|---|---|
| 요구사항 확인 | `docs/requirements.md` |
| 시스템 구조 확인 | `docs/architecture.md` |
| 데이터 모델 확인 | `docs/data-model.md` |
| API 계약 확인 | `docs/api-contract.md` |
| 화면/UX 확인 | `docs/screen-spec.md` |
| 테스트 기준 확인 | `docs/testing-strategy.md` |
| 현재 진행 상태 확인 | `docs/current-state.md` |
| Codex/Claude agent-skill 연결 | `docs/ai-agent-skill-guide.md` |

## Claude 작업 원칙

- 관리자/사용자 권한, 학교/반/학생/기록 관계를 임의로 단순화하지 않습니다.
- 통계와 결과통지서에 쓰이는 값은 계산 기준, 기간, 단위를 문서나 코드에 명확히 남깁니다.
- DB 스키마, API 응답 형태, 인증 방식 변경은 영향 범위를 먼저 설명하고 승인받습니다.
- Flutter와 Go 양쪽에 영향이 있는 변경은 프론트/백엔드 계약을 먼저 맞춥니다.
- Claude agent/skill 문서는 Codex에서도 역할 가이드로 재사용할 수 있게 `docs/ai-agent-skill-guide.md` 기준을 따릅니다.
- 작업 완료 후 부족한 부분과 다음 개선점을 보고합니다.
