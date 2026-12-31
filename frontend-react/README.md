# JumpRopeHist Web Frontend (React)

React 19 + TypeScript + Vite 기반의 반응형 웹 프론트엔드입니다.

## 주요 화면

- **인증**: 로그인, 회원가입, 비밀번호 변경 (RSA 공개키 암호화 + JWT 세션 관리)
- **학교·반 대시보드**: 담당 학교 추가(NEIS 검색/목록), 학교급 필터 설정, 학교별 반 조회·생성·수정
- **반 워크스페이스**: 학생·보호자 CRUD, XLSX/CSV 대량 등록 및 등록 양식 다운로드
- **출석 관리**: 반·일자별 출석 체크 및 일괄 저장
- **기록 관리 & 이력**: 반·일자·종목별 줄넘기 기록 시트 일괄 입력 및 조회
- **통계**: 기간·종목별 반 평균, 최고 기록, 일자별 추이 차트, 학생별 성장 지표

## 로컬 실행

```bash
cp .env.example .env.local
npm install
npm run dev
```

- 기본 접속 주소: `http://localhost:5173`
- 기본 API 주소: `.env.local`의 `VITE_API_BASE_URL` (기본값 `http://127.0.0.1:1010`)

## 검증

```bash
npm run lint
npm run build
```

## 배포 (Vercel)

Vercel 프로젝트의 Root Directory를 `frontend-react`로 설정합니다.

- **Framework Preset**: Vite
- **Build Command**: `npm run build`
- **Output Directory**: `dist`
- **Environment Variable**: `VITE_API_BASE_URL`
