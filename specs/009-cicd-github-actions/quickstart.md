# Quickstart & Configuração no GitHub: CI/CD (`009-cicd-github-actions`)

**Feature**: `009-cicd-github-actions` | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/009-cicd-github-actions/spec.md)

## 1. Configuração Inicial no GitHub (Uma única vez)

1. **Habilitar permissões do GHCR**:
   - No repositório no GitHub: **Settings → Actions → General → Workflow permissions**.
   - Selecione **Read and write permissions** (além do `permissions: packages: write` declarado no [cd.yml](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/.github/workflows/cd.yml)).
2. **Proteger a branch `main`**:
   - Vá em **Settings → Branches → Add branch protection rule**.
   - Em *Branch name pattern*, digite `main`.
   - Marque **Require a pull request before merging** e **Require status checks to pass before merging**.
   - Selecione os checks obrigatórios do [ci.yml](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/.github/workflows/ci.yml):
     - `Backend Go (vet, test -race, build)` (`backend-test`)
     - `Frontend React/Vite (test, lint, build)` (`frontend-test`)
     - `Docker Build Verification` (`docker-verify`)
   - *(O job `Security Scan (Advisory)` (`security-scan`) é informativo com `continue-on-error: true` e não bloqueia PRs).*
3. **Configurar Secrets (opcional para ativar Deploy Automático)**:
   - Vá em **Settings → Secrets and variables → Actions → New repository secret**.
   - **Para VPS com Docker Compose** ([docker-compose.prod.yml](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/docker-compose.prod.yml)): adicione `VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY` (e opcionalmente `VPS_APP_DIR`, padrão `~/trainki`). Na VPS, mantenha `docker-compose.prod.yml` e o arquivo `.env` com as variáveis reais (`MONGOSTRING`, `JWT_SECRET`, `GEMINI_API_KEY`, `SERPER_API_KEY`, etc.).
   - **Para PaaS (Render / Railway)**: adicione `DEPLOY_WEBHOOK_URL`.

## 2. Imagens Publicadas no GHCR

- `ghcr.io/gustgil/sistematenis-api:latest` e `:sha-<curto>` (ou `:vX.Y.Z`)
- `ghcr.io/gustgil/sistematenis-web:latest` e `:sha-<curto>` (ou `:vX.Y.Z`)

## 3. Validação Local Equivalente ao CI

```powershell
# Backend (mesmos comandos do job backend-test)
go vet ./...
go test -race -short -count=1 ./...
go build ./...

# Frontend (mesmos comandos do job frontend-test)
npm --prefix web/SistemaTenis test
npm --prefix web/SistemaTenis run lint
npm --prefix web/SistemaTenis run build
```
