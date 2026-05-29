# AI Agent / Skill 사용 가이드

이 문서는 Claude Code 템플릿의 agent/skill 개념을 JumpRopeHist에서 Codex도 사용할 수 있게 연결한 기준입니다.

## 결론

Codex도 이 세션에서 다음 두 가지를 사용할 수 있습니다.

| 구분 | Codex에서의 의미 | 사용 기준 |
|---|---|---|
| Skill | 로컬 `SKILL.md` 지침을 읽고 그 절차를 따르는 기능 | 작업이 skill 설명과 맞으면 사용 |
| Subagent | 별도 에이전트에게 병렬/위임 작업을 맡기는 기능 | 사용자가 명시적으로 에이전트/병렬/위임을 요청한 경우 |

Claude의 `.claude/agents/*.md`, `.claude/skills/*/SKILL.md` 같은 문서는 Codex에서 그대로 실행되는 도구가 아닙니다.
대신 역할별 작업 가이드로 읽고 현재 세션에서 직접 수행합니다.

## Codex skill 사용 규칙

Codex는 현재 세션에 제공된 skill 목록에서 작업과 맞는 skill이 있으면 해당 `SKILL.md`를 먼저 읽고 따릅니다.

예시:

| 작업 | 사용할 수 있는 skill |
|---|---|
| 새 skill 만들기 | `skill-creator` |
| skill 설치/검색 | `skill-installer`, `find-skills` |
| Flutter UI/화면 개선 | `frontend-design` |
| HTML 고보정 프로토타입/디자인 데모 | `huashu-design` |
| OpenAI API 문서 확인 | `openai-docs` |
| Spec Kit 문서화/분석/구현 | `speckit-*` |

주의:

- skill은 현재 세션에 실제로 제공된 목록만 사용할 수 있습니다.
- skill이 없으면 같은 절차를 일반 작업으로 수행합니다.
- skill이 참조하는 파일은 필요한 만큼만 읽습니다.

## Codex subagent 사용 규칙

Codex subagent는 사용자가 아래처럼 명시적으로 요청한 경우에만 사용합니다.

- "에이전트 써서 나눠서 해줘"
- "병렬로 조사해줘"
- "서브에이전트로 리뷰 돌려줘"
- "worker/explorer 시켜줘"

사용 가능한 대표 역할:

| 역할 | 용도 |
|---|---|
| `explorer` | 코드베이스 특정 질문 조사 |
| `worker` | 분리 가능한 구현 작업 |
| `ce-security-reviewer` | 인증/권한/입력 검증 리뷰 |
| `ce-api-contract-reviewer` | API 계약 변경 리뷰 |
| `ce-data-integrity-guardian` | DB/데이터 무결성 리뷰 |
| `ce-testing-reviewer` | 테스트 누락/취약한 검증 리뷰 |
| `ce-coherence-reviewer` | 문서 일관성 리뷰 |

기본 원칙:

- 바로 다음 작업을 막는 핵심 작업은 메인 세션에서 직접 처리합니다.
- 병렬로 해도 충돌이 적은 조사, 리뷰, 분리된 구현만 위임합니다.
- 코드 수정 subagent는 담당 파일 범위를 명확히 지정합니다.
- 여러 에이전트가 같은 파일을 동시에 수정하지 않게 합니다.

## Claude agent 문서 재사용 방식

템플릿에 있던 Claude agent 역할은 JumpRopeHist에서는 아래처럼 해석합니다.

| Claude agent 역할 | Codex에서의 사용 방식 | JumpRopeHist 적용 예 |
|---|---|---|
| product-planner | 요구사항/범위 정리 가이드 | 결과통지서 범위, 관리자/사용자 정책 정리 |
| frontend-engineer | Flutter 화면 구현 가이드 | 학교/반/학생/기록 입력 화면 |
| backend-engineer | Go API/DB 구현 가이드 | 인증, 학교/반/기록 API |
| data-integration | 외부 연동/데이터 흐름 가이드 | 추후 학교 검색 API, 통지서 발송 |
| ux-designer | 화면 흐름/사용성 가이드 | 모바일 입력 흐름, 통계 화면 |
| qa-compliance | 테스트/검증 가이드 | 통계 산식 검증, 권한 검증 |

## 프로젝트 작업별 권장 흐름

### 요구사항/문서 작업

1. `AGENTS.MD`
2. `docs/PROJECT_BRIEF_FOR_AI.md`
3. `docs/requirements.md`
4. 필요 시 `docs/ai-agent-skill-guide.md`

권장 역할:

- product-planner 관점
- coherence-reviewer 관점
- scope-guardian 관점

### Flutter 화면 작업

1. `docs/screen-spec.md`
2. `docs/current-state.md`
3. 실제 `frontend/lib/...` 코드

권장 skill/역할:

- `frontend-design`
- frontend-engineer 관점
- 필요 시 explorer로 기존 화면 구조 조사

### Go 백엔드 작업

1. `docs/api-contract.md`
2. `docs/data-model.md`
3. `backend-go/GO_COMMANDS.md`
4. 실제 `backend-go/...` 코드

권장 역할:

- backend-engineer 관점
- api-contract-reviewer 관점
- security-reviewer 관점
- data-integrity-guardian 관점

### 통계/결과통지서 작업

1. `docs/requirements.md`
2. `docs/data-model.md`
3. `docs/api-contract.md`
4. `docs/testing-strategy.md`

권장 역할:

- product-planner 관점
- data-integrity-guardian 관점
- testing-reviewer 관점

통계/결과통지서 작업에서는 아래를 반드시 명시합니다.

- 대상 학생/반/학교
- 기준 기간
- 종목
- 계산 산식
- 단위
- 원본 기록과의 연결

## 연결 기준

앞으로 AI에게 작업을 맡길 때는 아래처럼 말하면 됩니다.

```text
frontend-engineer 관점으로 ClassListScreen 복구해줘.
필요하면 explorer 에이전트로 기존 Flutter 구조 조사하고 진행해줘.
```

```text
api-contract-reviewer 관점으로 학교/반 API 문서랑 백엔드 코드가 맞는지 봐줘.
```

```text
결과통지서 통계 산식은 data-integrity-guardian 관점으로 검토해줘.
```

Codex는 위 표현을 실제 제공된 skill/subagent 기능과 현재 프로젝트 문서에 맞춰 해석합니다.
