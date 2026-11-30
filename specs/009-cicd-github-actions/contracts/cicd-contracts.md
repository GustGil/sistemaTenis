# Workflow Contracts: CI/CD (`009-cicd-github-actions`)

**Feature**: `009-cicd-github-actions` | **Date**: 2026-11-29

## 1. Contrato do `ci.yml` (Checks Obrigatórios para Branch Protection)

- **Workflow File**: `.github/workflows/ci.yml`
- **Triggers**: `push` (`main`), `pull_request` (`main`)
- **Required Status Check Names**:
  - `backend-test`: `go vet ./...`, `go test -race -short -count=1 ./...`, `go build ./...`
  - `frontend-test`: `npm ci`, `npm test`, `npm run lint`, `npm run build` (em `web/SistemaTenis`)
  - `docker-verify`: Buildx `--push=false` para `./Dockerfile` e `./web/SistemaTenis/Dockerfile`
- **Advisory Check**:
  - `security-scan`: `govulncheck ./...` e `npm audit --audit-level=high`

## 2. Contrato do `cd.yml` (Publicação GHCR & Deploy)

- **Workflow File**: `.github/workflows/cd.yml`
- **Triggers**: `push` (`branches: [main]`, `tags: ['v*']`), `workflow_dispatch`
- **Permissions**:
  - `contents: read`
  - `packages: write`
- **Outputs**:
  - Imagens publicadas em `ghcr.io/<owner>/sistematenis-api` e `ghcr.io/<owner>/sistematenis-web`
  - Deploy condicional em VPS (`secrets.VPS_HOST != ''`) ou PaaS (`secrets.DEPLOY_WEBHOOK_URL != ''`)
