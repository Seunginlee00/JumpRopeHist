# JumpRopeHist

> 강사와 관리자를 위한 **학생 줄넘기 기록·출석·통계 관리 플랫폼**  
> Go REST API 서버를 중심으로 **React 반응형 웹**과 **Flutter 모바일 앱**을 함께 연동하는 풀스택 프로젝트입니다.

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-REST_API-008ECF)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-GORM-4169E1?logo=postgresql&logoColor=white)
![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)
![TypeScript](https://img.shields.io/badge/TypeScript-6.0-3178C6?logo=typescript&logoColor=white)
![Flutter](https://img.shields.io/badge/Flutter-3.11-02569B?logo=flutter&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Multi--Stage-2496ED?logo=docker&logoColor=white)
![Terraform](https://img.shields.io/badge/Terraform-IaC-844FBA?logo=terraform&logoColor=white)
![Kubernetes](https://img.shields.io/badge/Kubernetes-ArgoCD_GitOps-326CE5?logo=kubernetes&logoColor=white)

---

## 프로젝트 소개

방과후·학교 체육 현장에서 한 명의 강사가 여러 학교와 반을 담당할 때, 종이 출석부나 스프레드시트로 관리하던 **학생 명단·출석·종목별 줄넘기 횟수·기간별 성장 통계**를 한곳에서 체계적으로 관리할 수 있도록 개발했습니다.

- **멀티 클라이언트 아키텍처**: 단일 Go 백엔드 API에 React 반응형 웹(`frontend-react`)과 Flutter 앱(`frontend`)을 모두 연결해 PC·모바일 어디서든 동일한 데이터를 다룹니다.
- **현장 입력 효율화**: 엑셀/CSV 학생 대량 등록 및 양식 다운로드, 반·일자별 출석/기록 시트 일괄 저장 기능을 제공합니다.
- **정확한 통계 추적**: 결석·미입력 데이터를 분리해 실제 기록 기준으로 반 평균, 최고 기록, 학생별 변화량 및 날짜별 추이를 산출합니다.

---

## 주요 기능

| 영역 | 주요 구현 내용 |
|---|---|
| **인증 및 보안** | RSA-2048 공개키 기반 비밀번호 전송 암호화, `bcrypt` 해싱 저장, JWT 인증 및 역할 기반 접근 제어(`ADMIN` / `TEACHER` / `USER`) |
| **학교 관리 & NEIS 연동** | NEIS 교육정보 개방포털 API 연동 학교 검색 및 교육청 단위 일괄 적재, 강사별 담당 학교(`my-schools`) 및 학교급(초·중·고) 필터 설정 |
| **반 관리** | 학교별 반 CRUD, 연도·학기·학년 관리, 반 이름 미입력 시 `학교명 N학년 A반` 형식 자동 네이밍 |
| **학생 & 보호자 관리** | 학생 인적사항(`Students`)과 학기별 반 소속(`StudentInfo`) 분리 설계, 보호자 관계 관리, **XLSX/CSV 대량 업로드 및 템플릿 다운로드** |
| **출석 & 줄넘기 기록** | 반·일자별 출석 체크 일괄 저장, 종목별(기본 5종 자동 시드 + 커스텀 종목) 기록 시트 조회 및 벌크 저장 |
| **통계 & 추이 분석** | 기간·종목 기준 반 전체 통계(평균·최고 기록·참여 인원·일자별 추이) 및 학생 개별 성장 통계(최고·평균·최근 기록·변화량) |
| **인프라 & DevOps** | Go 멀티스테이지 Docker 이미지, Terraform 기반 선언형 인프라(IaC), Kubernetes 매니페스트 및 ArgoCD GitOps 자동 동기화 구성 |

---

## 시스템 아키텍처

```mermaid
flowchart LR
    Web["React Web (Vite + TS)\n반응형 웹 / Vercel"] -->|REST API| API
    App["Flutter App\nAndroid / iOS / Web"] -->|REST API| API

    subgraph Backend["Go Backend (Gin + GORM)"]
        API["Router & Middleware\n(CORS · JWT · RBAC)"]
        API --> Auth["Auth\n(RSA-2048 · bcrypt · JWT)"]
        API --> Domain["Domain Controllers\n(School · Class · Student · Log · Stats)"]
    end

    Domain --> DB[("PostgreSQL")]
    Domain -->|학교 검색·적재| NEIS["NEIS Open API"]
```

---

## 기술 스택

| 구분 | 기술 |
|---|---|
| **Backend** | Go 1.25, Gin, GORM, PostgreSQL, JWT (`golang-jwt`), `bcrypt`, `excelize` |
| **Web Frontend** | React 19, TypeScript, Vite, React Router, `jsencrypt`, `lucide-react` |
| **Mobile Frontend** | Flutter (Dart 3.11), Material 3, `http`, `encrypt` / `pointycastle`, `shared_preferences` |
| **External API / Deploy** | NEIS 교육정보 개방포털 API, Vercel (Web Frontend) |
| **Infra / DevOps** | Docker (Multi-Stage), Terraform (IaC), Kubernetes, ArgoCD (GitOps) |

---

## 프로젝트 구조

```text
JumpRopeHist/
├── backend-go/               # Go REST API 서버 (Gin + GORM + PostgreSQL)
│   ├── main.go               # 서버 진입점, DB AutoMigrate, 기본 종목 시드, CORS
│   ├── Dockerfile            # Go 1.25 멀티스테이지 빌드 + non-root + healthcheck
│   ├── config/               # DB 연결 설정
│   ├── middleware/           # JWT 인증 및 관리자 권한 미들웨어
│   ├── models/               # GORM 도메인 모델 (12개 테이블)
│   ├── routes/               # REST API 라우팅 정의
│   ├── utils/                # 공통 응답, JWT, RSA 암복호화 유틸
│   ├── auth/                 # 로그인, 회원가입, 공개키, 비밀번호 변경
│   ├── school/               # 학교 관리, NEIS 연동, 담당 학교/학교급 설정
│   ├── class/                # 반 CRUD 및 자동 네이밍
│   ├── student/              # 학생·보호자 CRUD, 엑셀 대량 등록/양식
│   ├── jump_rope_type/       # 줄넘기 종목 CRUD
│   └── student_log/          # 출석부, 기록 시트, 반/학생 통계 집계
├── frontend-react/           # React + TypeScript + Vite 반응형 웹
│   ├── src/
│   │   ├── App.tsx           # 라우팅 및 주요 화면(대시보드, 반, 출석, 기록, 통계)
│   │   ├── lib/              # API 클라이언트(RSA 암호화·JWT) 및 세션 관리
│   │   └── types.ts          # 도메인 타입 정의
│   └── vercel.json           # Vercel SPA 라우팅 설정
├── frontend/                 # Flutter 모바일 클라이언트
│   └── lib/
│       ├── screens/          # 로그인, 회원가입, 비밀번호 변경, 학교/반 화면
│       └── services/         # Go API 연동 서비스 레이어
├── infra/terraform/          # Terraform IaC (Docker 네트워크·PostgreSQL·Go 백엔드)
├── k8s/                      # Kubernetes 매니페스트 및 ArgoCD GitOps 설정
└── docs/                     # 기술 문서
    ├── architecture.md       # 시스템 아키텍처 및 인증 흐름
    ├── data-model.md         # ERD 및 테이블 설계
    ├── api-contract.md       # REST API 명세
    ├── run.md                # 로컬 실행 및 테스트 가이드
    └── devops-local-guide.md # Terraform(IaC) + Kubernetes/ArgoCD(GitOps) 가이드
```

---

## 빠른 시작

### 1. 백엔드 실행 (`backend-go`)

```bash
cd backend-go
cp .env.example .env
# .env에 PostgreSQL 접속 정보와 JWT_SECRET 입력
go mod download
go run .
```

- 서버 주소: `http://localhost:1010` (`GET /health`로 상태 확인)
- 시작 시 GORM `AutoMigrate`가 테이블을 자동 생성하고 기본 줄넘기 종목 5개를 시드합니다.

### 2. React 웹 실행 (`frontend-react`)

```bash
cd frontend-react
cp .env.example .env.local
npm install
npm run dev
```

- 접속 주소: `http://localhost:5173` (기본 API: `http://127.0.0.1:1010`)

### 3. Flutter 앱 실행 (`frontend`)

```bash
cd frontend
flutter pub get
flutter run -d chrome
```

---

## 문서

- [시스템 아키텍처 및 인증 흐름](docs/architecture.md)
- [데이터 모델 (ERD & 스키마)](docs/data-model.md)
- [REST API 명세](docs/api-contract.md)
- [로컬 실행 및 검증 가이드](docs/run.md)
- [IaC(Terraform) & GitOps(ArgoCD) 로컬 검증 가이드](docs/devops-local-guide.md)
