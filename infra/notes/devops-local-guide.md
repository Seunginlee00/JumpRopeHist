# JumpRopeHist 로컬 IaC(Terraform) + GitOps(ArgoCD) 검증 가이드

클라우드 과금 없이 로컬 환경에서 `JumpRopeHist` Go 백엔드(`backend-go/`)를 대상으로 아래 두 가지 DevOps 흐름을 직접 구성·검증하기 위한 실행 문서입니다.

1. **IaC (Terraform + Docker Provider)**: 선언형 인프라 정의 → `init / plan / apply / destroy` 및 `terraform.tfstate` 확인
2. **GitOps (Local Kubernetes + ArgoCD)**: Git 저장소의 `k8s/` 매니페스트 변경(`replicas: 1 → 2` 또는 이미지 태그 변경) 시 ArgoCD 자동 Sync 및 Self-Heal 확인

---

## 0. 파일 구성

```text
JumpRopeHist/
├── backend-go/
│   ├── Dockerfile              # Go 1.25 멀티스테이지 빌드 + non-root + /health 체크
│   ├── .dockerignore           # .env, *.exe 등 불필요/민감 파일 제외
│   └── config/database.go      # 컨테이너 동시 기동 대비 DB 연결 재시도(backoff) 반영
├── infra/terraform/
│   ├── providers.tf            # kreuzwerker/docker 프로바이더
│   ├── variables.tf            # 포트/DB/JWT/이미지 태그 변수 정의
│   ├── main.tf                 # Docker 네트워크 + 볼륨 + PostgreSQL + Go 백엔드
│   ├── outputs.tf              # 헬스체크 URL 및 생성 리소스 출력
│   └── terraform.tfvars.example
└── k8s/
    ├── namespace.yaml          # jumprope 네임스페이스
    ├── configmap.yaml          # 비민감 환경변수
    ├── secret.yaml             # 로컬 검증용 더미 시크릿
    ├── postgres.yaml           # PostgreSQL PVC + Deployment + Service
    ├── deployment.yaml         # Go 백엔드 Deployment (/health probe 포함)
    ├── service.yaml            # Go 백엔드 ClusterIP Service
    └── argocd/
        └── application.yaml    # ArgoCD Application (k8s/ 경로 감시, recurse: false)
```

---

## 1. 사전 준비 (Windows 기준)

Docker Desktop이 실행 중이어야 합니다.

```powershell
# Terraform 설치 (미설치 시)
winget install Hashicorp.Terraform

# 로컬 Kubernetes 선택지 (둘 중 하나)
# 방법 A) Docker Desktop -> Settings -> Kubernetes -> Enable Kubernetes 체크 (가장 간편)
# 방법 B) kind 사용 시
winget install Kubernetes.kind
```

설치 후 새 PowerShell 창에서 확인:

```powershell
docker version
terraform version
kubectl version --client
```

---

## 2. 파트 1 — IaC (Terraform + Docker Provider)

### 2-1. 초기화 및 변경 계획 미리 보기

```powershell
cd infra/terraform
terraform init
terraform plan
```

확인 포인트:
- `docker_network.jumprope`, `docker_volume.postgres_data`, `docker_image.*`, `docker_container.*`가 생성 예정(`+ create`)으로 출력됩니다.
- `variables.tf`의 기본값을 바꾸고 싶다면 `terraform.tfvars.example`을 `terraform.tfvars`로 복사해 수정합니다.

### 2-2. 인프라 생성 및 동작 확인

```powershell
terraform apply
```

적용 완료 후 출력된 `backend_health_url`로 헬스체크를 확인합니다.

```powershell
curl.exe http://localhost:1010/health
docker ps --filter "name=jumprope"
```

### 2-3. 상태 파일(State) 및 변경 감지 확인

```powershell
# Terraform이 관리 중인 리소스 목록 조회
terraform state list

# 예: 호스트 포트만 바꿔서 plan diff 확인 (선언형 변경 미리 보기)
terraform plan -var="backend_external_port=1020"
```

> `infra/terraform/terraform.tfstate` 파일을 열어보면 실제 Docker 컨테이너 ID, 네트워크, 마운트 정보가 JSON으로 기록되어 있습니다. `.gitignore`에 의해 Git에는 커밋되지 않습니다.

### 2-4. 리소스 일괄 정리

```powershell
terraform destroy
```

---

## 3. 파트 2 — GitOps (Local K8s + ArgoCD)

### 3-1. Go 백엔드 이미지 빌드

프로젝트 루트에서 실행합니다.

```powershell
docker build -t jumprope-backend:v1 ./backend-go
```

- **Docker Desktop Kubernetes**를 쓰는 경우: 빌드된 로컬 이미지를 `imagePullPolicy: IfNotPresent`로 바로 인식합니다.
- **kind**를 쓰는 경우: 클러스터 생성 후 이미지를 클러스터 노드에 로드해야 합니다.

```powershell
kind create cluster --name jumprope
kind load docker-image jumprope-backend:v1 --name jumprope
```

### 3-2. ArgoCD 설치 및 UI 접속

```powershell
kubectl create namespace argocd
kubectl apply -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml

# ArgoCD 서버가 Ready 상태가 될 때까지 대기
kubectl rollout status deployment/argocd-server -n argocd
```

초기 admin 비밀번호 확인 및 포트포워딩:

```powershell
# 초기 비밀번호 확인 (PowerShell)
$pw = kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath="{.data.password}"
[System.Text.Encoding]::UTF8.GetString([System.Convert]::FromBase64String($pw))

# 별도 터미널에서 UI 포트포워딩 (https://localhost:8443 접속, ID: admin)
kubectl port-forward svc/argocd-server -n argocd 8443:443
```

### 3-3. GitHub 레포 연결 및 최초 Sync

1. 현재 변경사항(`backend-go/`, `k8s/`, `infra/terraform/` 등)을 본인 GitHub 레포에 커밋·푸시합니다.
2. `k8s/argocd/application.yaml`의 `repoURL`과 `targetRevision`을 본인 레포 주소/브랜치로 수정합니다.
3. Application 리소스를 클러스터에 적용합니다.

```powershell
kubectl apply -f k8s/argocd/application.yaml
```

4. ArgoCD UI(`https://localhost:8443`)에서 `jumprope-backend` 앱이 **Synced / Healthy**가 되는지 확인하고, 로컬에서 백엔드 `/health`를 호출해 봅니다.

```powershell
kubectl get pods -n jumprope
kubectl port-forward svc/jumprope-backend -n jumprope 1010:8080
# 다른 창에서
curl.exe http://localhost:1010/health
```

### 3-4. GitOps 핵심 검증 (Pull 기반 자동 Sync & Self-Heal)

1. **자동 Sync 테스트 (`replicas: 1 → 2`)**
   - `k8s/deployment.yaml`에서 `replicas: 1`을 `replicas: 2`로 수정 후 `git commit && git push`
   - 기본 폴링 주기(약 3분, UI에서 `Refresh` 클릭 시 즉시) 내 ArgoCD가 변경을 감지하고 Pod를 2개로 확장하는 것을 확인합니다.
   - `kubectl get pods -n jumprope`로 `jumprope-backend` Pod 2개가 모두 `Running (1/1)`인지 확인합니다.
2. **Self-Heal 테스트 (상태 드리프트 자동 복구)**
   - 수동으로 `kubectl scale deployment jumprope-backend -n jumprope --replicas=1` 실행
   - `selfHeal: true` 정책에 의해 ArgoCD가 Git 선언 상태(`replicas: 2`)로 자동 원복하는 것을 확인합니다.

---

## 4. 포트폴리오 캡처 체크리스트

실제 실행 후 아래 4장 정도를 남겨두면 설명력이 크게 올라갑니다.

1. `terraform plan` / `terraform apply` 완료 터미널 화면 + `curl http://localhost:1010/health` 응답
2. ArgoCD UI에서 `jumprope-backend` 토폴로지가 `Synced / Healthy`로 표시된 화면
3. Git 커밋(`replicas: 1 → 2`) 직후 ArgoCD 자동 Sync로 Pod가 2개로 늘어난 화면 (`kubectl get pods -n jumprope` 포함)
4. `kubectl scale`로 수동 변경 후 Self-Heal로 원복되는 ArgoCD 이벤트/히스토리 화면

---

## 5. 면접 꼬리질문 대비 — 코드 레벨에서 짚고 갈 개선 포인트

단순히 툴을 띄워본 것을 넘어, 실제 `JumpRopeHist` 코드에 적용하면서 확인한 실무 이슈들입니다.

1. **컨테이너 기동 순서(DB Race Condition)**
   - 초기 `backend-go/config/database.go`는 DB 연결 실패 시 즉시 `log.Fatal`로 종료되어, PostgreSQL과 동시 기동 시 초기 CrashLoop가 발생할 수 있었습니다.
   - `DB_CONNECT_MAX_RETRIES` / `DB_CONNECT_RETRY_INTERVAL_SEC` 기반 재시도 로직을 추가하고, K8s `readinessProbe`와 조합해 DB 준비 전 트래픽 유입을 막았습니다.
2. **다중 레플리카(`replicas >= 2`) 시 Stateless 한계 (RSA 키)**
   - 현재 `backend-go/utils/rsa.go`의 `InitRSAKeys()`는 프로세스 기동 시마다 메모리 내부에 랜덤 RSA 키쌍을 생성합니다.
   - 레플리카가 2개 이상이면 Pod A에서 받은 공개키로 암호화한 로그인 요청이 Pod B로 라우팅될 때 복호화가 실패합니다.
   - **개선 방향**: 운영 환경에서 수평 확장하려면 RSA 키를 K8s Secret/KMS에서 공통 주입하도록 변경하거나, 애플리케이션 계층 암호화 대신 Ingress/TLS(HTTPS) 종단으로 전환해야 합니다.
3. **Secret 및 Terraform State 보안/협업**
   - `k8s/secret.yaml`은 로컬 재현용 더미 값이며, 실제 운영에서는 Sealed Secrets나 External Secrets Operator로 시크릿을 분리 관리합니다.
   - `terraform.tfstate`도 로컬 파일이 아닌 원격 백엔드(S3 + Lock 등)로 이관해야 팀 협업 시 동시 수정 충돌을 방지할 수 있습니다.
