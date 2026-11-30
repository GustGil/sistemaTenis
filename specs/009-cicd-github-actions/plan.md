# Implementation Plan: Pipeline de CI/CD com GitHub Actions e GHCR

**Branch**: `009-cicd-github-actions` | **Date**: 2026-11-29 | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/009-cicd-github-actions/spec.md)

**Input**: Feature specification from `/specs/009-cicd-github-actions/spec.md`

## Summary

Implementar o fluxo completo de **CI/CD** no GitHub Actions para o projeto **Trainki (`Sistema Tenis`)** aproveitando a infraestrutura Docker existente ([Dockerfile](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/Dockerfile), [web/SistemaTenis/Dockerfile](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/web/SistemaTenis/Dockerfile) e [docker-compose.yml](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/docker-compose.yml)) e as suítes offline (`go test -race -short` e `npm test`):
1. **`.github/workflows/ci.yml`**: Pipeline de Integração Contínua acionada em `push` e `pull_request` para `main`, executando em paralelo `backend-test` (Go `1.25.1`, `go vet`, `go test -race -short`, `go build`), `frontend-test` (Node `22`, `npm ci`, `npm test`, `npm run lint`, `npm run build`) e `security-scan` (`govulncheck` + `npm audit`), seguidos pelo job `docker-verify` (Buildx sem push).
2. **`.github/workflows/cd.yml`**: Pipeline de Entrega Contínua acionada em `push` na `main`, tags `v*` e `workflow_dispatch`, construindo e publicando as imagens `ghcr.io/<owner>/sistematenis-api` e `ghcr.io/<owner>/sistematenis-web` no **GHCR** (`GITHUB_TOKEN` com `packages: write`) e disparando deploy condicional em **VPS (Docker Compose via SSH)** ou **PaaS (Deploy Hook HTTP)** conforme os Secrets configurados.
3. **Suporte ao Docker Compose em Produção (`docker-compose.prod.yml` ou overrides com `image:`)**: Permitir que a VPS faça `docker compose pull && docker compose up -d` diretamente das imagens do GHCR sem compilar no servidor.

## Technical Context

**CI/CD Platform**: GitHub Actions (`ubuntu-latest`)  
**Backend Stack**: Go `1.25.1` ([go.mod](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/go.mod)), `go vet`, `go test -race -short -count=1 ./...`, `go build ./...`  
**Frontend Stack**: Node `22`, React 19 + Vite 8 + `oxlint` + `node --test` ([web/SistemaTenis/package.json](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/web/SistemaTenis/package.json))  
**Containerization**: Docker Buildx + BuildKit cache (`type=gha`), multi-stage [Dockerfile](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/Dockerfile) e [web/SistemaTenis/Dockerfile](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/web/SistemaTenis/Dockerfile)  
**Container Registry**: GitHub Container Registry (`ghcr.io`) via `GITHUB_TOKEN` (`packages: write`)  
**Target Deploy**: GHCR (obrigatório) + Deploy condicional em VPS (SSH + `docker compose`) ou PaaS (Webhook HTTP)  
**Constraints**: Zero segredos versionados; testes de CI 100% independentes de MongoDB Atlas / APIs pagas (`-short`); `concurrency` por branch/PR para economizar minutos de Actions.

## Constitution Check

- **I. Qualidade de Código, Entrega Sólida e Concisa**: **PASS** — Workflows declarativos enxutos, permissões mínimas (`contents: read` no CI; `packages: write` apenas no CD), sem scripts duplicados.
- **II. Idempotência e Confiabilidade de Pipeline**: **PASS** — `concurrency` cancela execuções obsoletas; builds determinísticos com `npm ci` e `go mod download`; tags imutáveis `:sha-<curto>` além de `:latest`.
- **III. Desacoplamento de Provedores**: **PASS** — Testes unitários do CI rodam offline com fakes/mocks (`-short`), desacoplados de MongoDB Atlas, Gemini e Serper.
- **IV. Precisão de Dados, Privacidade e Armazenamento Enxuto**: **PASS** — Nenhuma credencial (`.env`) entra nas imagens Docker (`.dockerignore` ativo) ou nos logs do Actions.
- **V. Segurança de Sessão e Observabilidade em Tempo Real**: **PASS** — Nginx SSE e cookies `HttpOnly` preservados nas imagens publicadas no GHCR.
- **VI. Compatibilidade de APIs, Limites de Serviços e Migrações**: **PASS** — Aditivo; não altera contratos REST/SSE nem esquemas do MongoDB.

## Project Structure

### Documentation (this feature)

```text
specs/009-cicd-github-actions/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
└── contracts/
    └── cicd-contracts.md
```

### Target Files (repository root)

```text
.github/
└── workflows/
    ├── ci.yml                 # Validação em PRs e pushes (backend-test, frontend-test, security-scan, docker-verify)
    └── cd.yml                 # Build & Push GHCR + Deploy condicional (VPS SSH ou PaaS Webhook)

docker-compose.prod.yml        # Compose leve para produção consumindo imagens prontas do GHCR (api + web)
```

## Fases de Implementação

### Fase 1: Pipeline de Integração Contínua (`.github/workflows/ci.yml`)
1. Configurar gatilhos `push` (`branches: [main]`), `pull_request` (`branches: [main]`) e `concurrency: group: ci-${{ github.ref }}, cancel-in-progress: true`.
2. **Job `backend-test`**:
   - `actions/checkout@v4`
   - `actions/setup-go@v5` com `go-version-file: go.mod` e `cache: true`
   - `go vet ./...`
   - `go test -race -short -count=1 ./...`
   - `go build ./...`
3. **Job `frontend-test`**:
   - `actions/checkout@v4`
   - `actions/setup-node@v4` com `node-version: '22'`, `cache: 'npm'`, `cache-dependency-path: web/SistemaTenis/package-lock.json`
   - `working-directory: web/SistemaTenis`: `npm ci`, `npm test`, `npm run lint`, `npm run build`
4. **Job `security-scan`** (não-bloqueante ou informativo para advisories, configurável):
   - `golang.org/x/vuln/cmd/govulncheck ./...` e `npm audit --audit-level=high` em `web/SistemaTenis`.
5. **Job `docker-verify`** (`needs: [backend-test, frontend-test]`):
   - `docker/setup-buildx-action@v3`
   - Build de verificação para `Dockerfile` (context `.`) e `web/SistemaTenis/Dockerfile` (context `./web/SistemaTenis`) com `push: false` e cache `type=gha`.

### Fase 2: Entrega Contínua & GHCR (`.github/workflows/cd.yml` + `docker-compose.prod.yml`)
1. Configurar gatilhos `push` (`branches: [main]`, `tags: ['v*']`) e `workflow_dispatch`, com `permissions: contents: read, packages: write`.
2. **Job `build-and-push`** (executa validação rápida ou reutiliza `ci.yml` via `workflow_call`):
   - Login em `ghcr.io` via `docker/login-action@v3` com `${{ github.actor }}` e `${{ secrets.GITHUB_TOKEN }}`.
   - `docker/metadata-action@v5` gerando tags `:sha-<curto>`, `:latest` (na `main`) e semver (em tags `v*`).
   - Build e push de `ghcr.io/${{ github.repository_owner }}/sistematenis-api` e `ghcr.io/${{ github.repository_owner }}/sistematenis-web`.
3. **Job `deploy`** (`needs: build-and-push`):
   - **Modo VPS (SSH)**: executa apenas se `secrets.VPS_HOST != ''`, usando `appleboy/ssh-action@v1` para atualizar o servidor com `docker compose -f docker-compose.prod.yml pull && docker compose -f docker-compose.prod.yml up -d --remove-orphans`.
   - **Modo PaaS (Webhook)**: executa apenas se `secrets.DEPLOY_WEBHOOK_URL != ''`, disparando `curl -fsS -X POST`.
   - Criar `docker-compose.prod.yml` na raiz referenciando as imagens do GHCR (`IMAGE_TAG=${IMAGE_TAG:-latest}`), com `env_file: .env` e os mesmos healthchecks de rede.

### Fase 3: Governança & Documentação Operacional
1. Documentar em `specs/009-cicd-github-actions/quickstart.md` o passo a passo exato de configuração no painel do GitHub:
   - **Branch Protection Rules** na `main` exigindo `backend-test`, `frontend-test` e `docker-verify`.
   - Lista completa de **Repository Secrets** para produção/deploy.

## Complexity Tracking

Nenhuma violação à Constituição identificada.
