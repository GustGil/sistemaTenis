---
description: "Task list for Pipeline de CI/CD com GitHub Actions e GHCR"
---

# Tasks: Pipeline de CI/CD com GitHub Actions e GHCR

**Input**: Design documents from `/specs/009-cicd-github-actions/`  
**Prerequisites**: [plan.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/009-cicd-github-actions/plan.md) (required), [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/009-cicd-github-actions/spec.md) (required for user stories), [research.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/009-cicd-github-actions/research.md), [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/009-cicd-github-actions/data-model.md), [cicd-contracts.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/009-cicd-github-actions/contracts/cicd-contracts.md)

**Organization**: Tarefas organizadas por User Story (`US1`, `US2`, `US3`) para entrega incremental e validação independente.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode rodar em paralelo (arquivos distintos, sem dependência de tarefas incompletas)
- **[Story]**: User story correspondente (`US1`, `US2`, `US3`)
- Caminhos exatos de arquivos incluídos em todas as descrições

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Preparação do diretório `.github/workflows/` e validação local dos comandos que serão automatizados no CI.

- [X] T001 Criar a estrutura de diretório `.github/workflows/` e validar localmente os comandos base `go vet ./...`, `go test -race -short -count=1 ./...` e `npm --prefix web/SistemaTenis test`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Manifesto Docker Compose de produção para consumo das imagens publicadas no GHCR (pré-requisito para o job de deploy em VPS).

- [X] T002 Criar `docker-compose.prod.yml` na raiz do repositório configurando os serviços `api` (`ghcr.io/${GITHUB_REPOSITORY_OWNER:-gustgil}/sistematenis-api:${IMAGE_TAG:-latest}`) e `web` (`ghcr.io/${GITHUB_REPOSITORY_OWNER:-gustgil}/sistematenis-web:${IMAGE_TAG:-latest}`) com `env_file: .env`, healthchecks, rede `trainki-net` e workers opcionais sob profile `workers`

**Checkpoint**: Base de produção pronta — implementação dos workflows de CI e CD pode iniciar.

---

## Phase 3: User Story 1 - Integração Contínua Automática em PRs e Pushes (Priority: P1) 🎯 MVP

**Goal**: Garantir que todo `push` e `pull_request` para `main` (e chamadas `workflow_call` vindas do CD) execute `backend-test`, `frontend-test` e `docker-verify` sem depender do MongoDB externo.

**Independent Test**: Executar os comandos do `ci.yml` localmente (ou abrir PR de teste) validando que `backend-test`, `frontend-test` e `docker-verify` passam isoladamente e usam cache oficial + `concurrency`.

### Implementation for User Story 1

- [X] T003 [US1] Criar `.github/workflows/ci.yml` com gatilhos `push` (`main`), `pull_request` (`main`), `workflow_call`, `permissions: contents: read` e `concurrency` (`cancel-in-progress: true`)
- [X] T004 [US1] Implementar os jobs `backend-test` (`actions/setup-go@v5` via `go.mod`, `go vet ./...`, `go test -race -short -count=1 ./...`, `go build ./...`) e `frontend-test` (`actions/setup-node@v4` Node `22`, `npm ci`, `npm test`, `npm run lint`, `npm run build` em `web/SistemaTenis`) em `.github/workflows/ci.yml`
- [X] T005 [US1] Implementar o job `docker-verify` (`needs: [backend-test, frontend-test]`) com `docker/setup-buildx-action@v3` e `docker/build-push-action@v6` (`push: false`, cache `type=gha`) validando `Dockerfile` e `web/SistemaTenis/Dockerfile` em `.github/workflows/ci.yml`

**Checkpoint**: User Story 1 funcional — todo PR e push para `main` possui portão automático de qualidade.

---

## Phase 4: User Story 2 - Entrega Contínua e Publicação de Imagens no GHCR (Priority: P1)

**Goal**: Após aprovação dos checks do `ci.yml`, publicar automaticamente as imagens `sistematenis-api` e `sistematenis-web` no GHCR (`ghcr.io`) e disparar deploy condicional para VPS (SSH) ou PaaS (Webhook).

**Independent Test**: Acionar `.github/workflows/cd.yml` via `workflow_dispatch` ou push na `main` e verificar publicação no `ghcr.io` com tags `:latest` e `:sha-<curto>`, além de execução condicional limpa quando `VPS_HOST` / `DEPLOY_WEBHOOK_URL` não estiverem configurados.

### Implementation for User Story 2

- [X] T006 [US2] Criar `.github/workflows/cd.yml` com gatilhos `push` (`branches: [main]`, `tags: ['v*']`) e `workflow_dispatch`, `permissions: contents: read, packages: write` e job `ci` reutilizando `./.github/workflows/ci.yml`
- [X] T007 [US2] Implementar o job `build-and-push` (`needs: ci`) em `.github/workflows/cd.yml` com `docker/login-action@v3` (`ghcr.io` via `GITHUB_TOKEN`), `docker/metadata-action@v5` (`:latest`, `:sha-<curto>`, `:v*`) e `docker/build-push-action@v6` publicando `sistematenis-api` e `sistematenis-web`
- [X] T008 [US2] Implementar o job `deploy` (`needs: build-and-push`) em `.github/workflows/cd.yml` com deploy condicional em VPS via `appleboy/ssh-action@v1` (quando `secrets.VPS_HOST != ''`, executando `docker compose -f docker-compose.prod.yml pull && up -d --remove-orphans`) e deploy em PaaS via webhook HTTP (quando `secrets.DEPLOY_WEBHOOK_URL != ''`)

**Checkpoint**: User Stories 1 e 2 completas — fluxo completo de CI + publicação no GHCR + deploy condicional.

---

## Phase 5: User Story 3 - Governança de Branch e Segurança de Segredos (Priority: P2)

**Goal**: Adicionar verificação informativa de vulnerabilidades (`govulncheck` + `npm audit`) no CI e garantir documentação clara de Branch Protection e Secrets sem expor credenciais.

**Independent Test**: Verificar que `security-scan` roda com `continue-on-error: true` em `.github/workflows/ci.yml` e que `quickstart.md` lista exatamente os nomes dos checks e Secrets.

### Implementation for User Story 3

- [X] T009 [P] [US3] Adicionar o job informativo `security-scan` (`continue-on-error: true`) executando `govulncheck ./...` e `npm audit --audit-level=high` em `.github/workflows/ci.yml`
- [X] T010 [P] [US3] Revisar e atualizar `specs/009-cicd-github-actions/quickstart.md` confirmando alinhamento exato com os nomes dos jobs (`backend-test`, `frontend-test`, `docker-verify`), tags do GHCR e Secrets de deploy

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Atualização do mapa arquitetural do projeto e verificação sintática final de todos os workflows e manifests.

- [X] T011 [P] Atualizar `docs/GAP_ANALYSIS.md` documentando o pipeline de CI/CD implementado (`.github/workflows/ci.yml`, `.github/workflows/cd.yml`, `docker-compose.prod.yml`)
- [X] T012 Validar sintaxe YAML dos workflows e executar validação local completa (`go vet ./...`, `go test -race -short -count=1 ./...`, `npm --prefix web/SistemaTenis test`, `npm --prefix web/SistemaTenis run lint`, `npm --prefix web/SistemaTenis run build`)

---

## Dependencies & Execution Order

- **Phase 1 (Setup)**: Início imediato (`T001`).
- **Phase 2 (Foundational)**: `T002` (`docker-compose.prod.yml`) pode ser criado antes de `cd.yml`.
- **Phase 3 (US1 - P1)**: `T003` → `T004` → `T005` (todos editam `.github/workflows/ci.yml` em sequência).
- **Phase 4 (US2 - P1)**: Depende de `ci.yml` e `docker-compose.prod.yml` (`T006` → `T007` → `T008` em `.github/workflows/cd.yml`).
- **Phase 5 (US3 - P2)**: `T009` e `T010` podem rodar em paralelo (`[P]`).
- **Phase 6 (Polish)**: `T011` e `T012` finalizam e validam tudo.

---

## Implementation Strategy

1. **MVP (`T001`–`T008`)**: Cria `docker-compose.prod.yml`, `.github/workflows/ci.yml` e `.github/workflows/cd.yml` com publicação automática no GHCR e deploy condicional.
2. **Hardening (`T009`–`T012`)**: Adiciona `security-scan` informativo, atualiza `GAP_ANALYSIS.md` e valida toda a suíte Go + Frontend localmente.
