# JumpRopeHist 로컬 DevOps 테스트 기록

## 1단계: Dockerfile 빌드/기동 먼저 확인 (3분)

> Docker Desktop이 켜져 있는지 확인한 뒤, 프로젝트 루트(`JumpRopeHist`) PowerShell에서 실행합니다.

```powershell
# 1) Go 백엔드 이미지 빌드
docker build -t jumprope-backend:v1 ./backend-go

# 2) 빌드된 이미지 확인
docker images jumprope-backend
```

여기까지 성공하면 Go 코드와 `backend-go/Dockerfile`은 정상입니다.

---

## 2단계: Terraform (IaC) 테스트 (10분)

### ① Terraform 설치 (최초 1회)

```powershell
winget install Hashicorp.Terraform
```

> 설치 후 새 PowerShell 창을 열거나, 현재 창에서 아래 명령으로 PATH를 새로 불러옵니다.

```powershell
$env:Path = [System.Environment]::GetEnvironmentVariable("Path","Machine") + ";" + [System.Environment]::GetEnvironmentVariable("Path","User")
```

### ② `init → plan → apply` 실행

```powershell
cd infra/terraform
terraform init
terraform plan
terraform apply
```

(`Do you want to perform these actions?` 나오면 `yes` 입력)

### ③ 정상 동작 확인 (캡처 📸)

![Terraform 적용 및 헬스체크 확인](./img.png)

```powershell
# 1) 컨테이너 2개(postgres, backend) 올라왔는지 확인
docker ps --filter "name=jumprope"

# 2) Go 백엔드 헬스체크 응답 확인 -> {"status":"ok", ...} 나오면 성공!
curl.exe http://localhost:1010/health

# 3) Terraform 상태 확인
terraform state list

# 4) 선언형 변경 미리보기(plan diff) 확인
terraform plan -var="backend_external_port=1020"
```

### ④ 정리

```powershell
terraform destroy
```

(`yes` 입력하면 네트워크·컨테이너·볼륨까지 깔끔하게 삭제됩니다.)

---

## 3단계: 로컬 K8s + ArgoCD (GitOps) 테스트 (15분)

### ① 로컬 K8s 켜기 (Docker Desktop 기준, `kind` 설치 불필요)

1. Docker Desktop 실행 → 우측 상단 톱니바퀴(`Settings`) → `Kubernetes` → **Enable Kubernetes** 체크 → `Apply & Restart`
2. 아래 명령으로 클러스터가 `Ready`인지 확인:

```powershell
kubectl get nodes
```

### ② `k8s/` 단독으로 먼저 잘 뜨는지 1차 확인 (선택이지만 추천)

```powershell
# 1단계에서 빌드한 jumprope-backend:v1 이미지를 그대로 씁니다
kubectl apply -f k8s/

# Pod 2개(postgres, backend)가 Running (1/1) 될 때까지 확인
kubectl get pods -n jumprope -w
```

둘 다 `1/1 Running`이 뜨면 `Ctrl+C`로 나온 뒤 헬스체크 확인:

```powershell
# 포트포워딩 (이 창 유지)
kubectl port-forward svc/jumprope-backend -n jumprope 1010:8080
```

새 PowerShell 창에서:

```powershell
curl.exe http://localhost:1010/health
```

확인 끝났으면 ArgoCD가 처음부터 관리하도록 한 번 지워둡니다:

```powershell
kubectl delete -f k8s/
```

### ③ ArgoCD 설치 및 UI 접속

```powershell
kubectl create namespace argocd
kubectl apply -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml
kubectl rollout status deployment/argocd-server -n argocd
```

초기 비밀번호 확인 후 UI 열기:

```powershell
# 비밀번호 출력 (ID는 admin)
$pw = kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath="{.data.password}"
[System.Text.Encoding]::UTF8.GetString([System.Convert]::FromBase64String($pw))

# UI 포트포워딩 -> 브라우저에서 https://localhost:8443 접속 (보안 경고는 '고급 -> 계속 진행')
kubectl port-forward svc/argocd-server -n argocd 8443:443
```

### ④ GitHub 연결 + GitOps Sync 테스트 (캡처 추천 📸)

1. `k8s/argocd/application.yaml`의 `repoURL`과 `targetRevision`(`master`) 확인
2. 현재 작업한 파일들을 GitHub에 커밋 & 푸시합니다. (Private 레포라면 ArgoCD UI → `Settings > Repositories > Connect Repo`에서 PAT 등록 필요, Public이면 바로 연결됨)
3. ArgoCD에 앱 등록:

```powershell
kubectl apply -f k8s/argocd/application.yaml
```

4. ArgoCD UI에서 **Synced / Healthy** 확인!
5. **[핵심 테스트]** `k8s/deployment.yaml`에서 `replicas: 1` → `replicas: 2`로 바꾸고 `git commit` & `git push`
   - ArgoCD UI에서 `Refresh` 누르거나 최대 3분 기다리면 자동으로 Pod가 2개로 늘어납니다.
   - `kubectl get pods -n jumprope`로 `jumprope-backend` Pod 2개 확인!
d