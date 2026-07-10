# JumpRopeHist React Frontend

JumpRopeHist의 웹 프론트엔드입니다. 기존 Flutter 프론트엔드는 `../frontend`에 보관하고, 이 프로젝트는 React + TypeScript + Vite로 실행합니다.

## 실행

```powershell
cd D:\sources\JumpRopeHist\frontend-react
Copy-Item .env.example .env.local
npm.cmd install
npm.cmd run dev
```

기본 접속 주소는 `http://localhost:5173`, 기본 API 주소는 `http://127.0.0.1:1010`입니다.

다른 백엔드를 사용할 때 `.env.local`에 다음 값을 설정합니다.

```text
VITE_API_BASE_URL=https://api.example.com
```

## 현재 이전된 기능

- 로그인, 회원가입, 비밀번호 변경
- JWT 로그인 유지 및 로그아웃
- 학교 목록 조회 및 수동 추가
- 학교별 반 필터와 검색
- 반 목록 조회 및 추가
- 반 메인 화면과 학생/기록/통계 후속 화면 자리

## 검증

```powershell
npm.cmd run lint
npm.cmd run build
```

## Vercel

Vercel 프로젝트의 Root Directory를 `frontend-react`로 지정합니다.

- Framework Preset: Vite
- Build Command: `npm run build`
- Output Directory: `dist`
- Environment Variable: `VITE_API_BASE_URL`

배포된 웹에서 API를 사용하려면 Go 백엔드도 외부에서 접근 가능한 HTTPS 주소로 배포하고, 백엔드 CORS에 Vercel 도메인을 허용해야 합니다.
