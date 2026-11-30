# Feature Specification: Pipeline de CI/CD com GitHub Actions e GHCR

**Feature Branch**: `009-cicd-github-actions`  
**Created**: 2026-11-29  
**Status**: Approved for Planning  
**Input**: User instructions: CI/CD com GitHub Actions (`ci.yml` + `cd.yml`), testes Go (`go vet`, `go test -race -short`, `go build`), testes Frontend (`npm ci`, `npm test`, `npm run lint`, `npm run build`), validação Docker Buildx, publicação no GHCR (`ghcr.io`), deploy automatizado (VPS via Docker Compose ou PaaS webhook), proteção da branch `main` e gestão de Secrets.

## Clarifications

### Session 2026-11-29

- Q: Quando a verificação de segurança (`govulncheck` no Go ou `npm audit` no frontend) detectar uma vulnerabilidade em alguma dependência durante o CI, o pipeline deve bloquear o merge ou apenas emitir um aviso? → A: Executar `govulncheck` e `npm audit` como verificação **informativa** (`continue-on-error: true`), exibindo o relatório no CI sem bloquear o merge.
- Q: Como o workflow de entrega contínua (`cd.yml`) deve se comportar ao fazer push na `main` ou criar uma tag `v*` antes de publicar as imagens no GHCR e acionar o deploy? (FR-005 / FR-006) → A: Reutilizar os testes do `ci.yml` como gate obrigatório antes do build/push no GHCR, e deixar o deploy condicional aos Secrets (`VPS_HOST` para SSH Docker Compose ou `DEPLOY_WEBHOOK_URL` para PaaS), sem falhar se ainda estiver só no GHCR.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Integração Contínua Automática em PRs e Pushes (Priority: P1)

Como mantenedor do projeto, quero que todo `push` ou `pull_request` para a branch `main` execute automaticamente a verificação completa do backend Go, do frontend React/Vite e da build dos Dockerfiles, para impedir que código quebrado ou com regressões chegue à branch principal.

**Independent Test**: Abrir um PR ou fazer push em uma branch e verificar que os jobs `backend-test`, `frontend-test` e `docker-verify` executam de forma isolada, sem depender de banco de dados externo, e reportam status verde/vermelho no GitHub.

### User Story 2 - Entrega Contínua e Publicação de Imagens no GHCR (Priority: P1)

Como operador da plataforma, quero que após aprovação na `main` (ou criação de tag `v*`) o pipeline construa e publique automaticamente as imagens Docker de produção da API (`api`) e do Frontend (`web`) no GitHub Container Registry (`ghcr.io`) e acione o deploy configurado (VPS Docker Compose ou PaaS), para reduzir trabalho manual e erros de implantação.

**Independent Test**: Fazer merge na `main` (ou acionar `workflow_dispatch`) e confirmar que as imagens `ghcr.io/gustgil/sistematenis-api` e `ghcr.io/gustgil/sistematenis-web` são publicadas com tags `:latest` e `:sha-<curto>` e que o step de deploy executa apenas quando os secrets do ambiente alvo estiverem configurados.

### User Story 3 - Governança de Branch e Segurança de Segredos (Priority: P2)

Como administrador do repositório, quero documentar e validar as regras de proteção da branch `main`, verificação de vulnerabilidades (`govulncheck` / `npm audit`) e uso exclusivo de GitHub Secrets para credenciais sensíveis, para manter o repositório seguro sem vazar `.env`.

**Independent Test**: Verificar que nenhum workflow imprime ou grava segredos no repositório e que o guia `quickstart.md` documenta os checks obrigatórios para Branch Protection.

## Requirements *(mandatory)*

- **FR-001**: O workflow `.github/workflows/ci.yml` DEVE ser disparado em `push` e `pull_request` para `main`, utilizando `concurrency` para cancelar execuções obsoletas na mesma branch/PR.
- **FR-002**: O job `backend-test` DEVE configurar Go a partir de `go.mod` com cache de módulos e executar `go vet ./...`, `go test -race -short -count=1 ./...` e `go build ./...`.
- **FR-003**: O job `frontend-test` DEVE configurar Node 22 com cache npm em `web/SistemaTenis/package-lock.json` e executar `npm ci`, `npm test`, `npm run lint` e `npm run build` no diretório `web/SistemaTenis`.
- **FR-004**: O job `docker-verify` DEVE depender de `backend-test` e `frontend-test` e validar a compilação das imagens `Dockerfile` e `web/SistemaTenis/Dockerfile` com `docker/build-push-action` (`push: false`). O job `security-scan` DEVE executar `govulncheck ./...` e `npm audit --audit-level=high` de forma informativa (`continue-on-error: true`) sem bloquear o merge.
- **FR-005**: O workflow `.github/workflows/cd.yml` DEVE rodar em `push` na `main`, tags `v*` e `workflow_dispatch`, reutilizando os checks do `ci.yml` (`workflow_call`) como gate obrigatório antes de autenticar no `ghcr.io` com `GITHUB_TOKEN` (`packages: write`) e publicar as imagens `sistematenis-api` e `sistematenis-web` com tags `:latest`, `:sha-<curto>` e `:v*` (quando tag).
- **FR-006**: O job de deploy do `cd.yml` DEVE executar de forma condicional aos Secrets configurados (VPS via SSH com `docker-compose.prod.yml` quando `VPS_HOST` estiver definido, ou PaaS via HTTP POST quando `DEPLOY_WEBHOOK_URL` estiver definido), concluindo com sucesso mesmo quando apenas a publicação no GHCR estiver ativa.
- **FR-007**: Nenhuma credencial sensível (`.env`, `MONGOSTRING`, `JWT_SECRET`, `GEMINI_API_KEY`, `SERPER_API_KEY`, chaves SSH) PODE ser versionada no repositório; todas DEVEM ser consumidas via GitHub Actions Secrets.

## Success Criteria *(mandatory)*

- **SC-001**: 100% dos checks de CI (`backend-test`, `frontend-test`, `docker-verify`) executam sem exigir conexão ao MongoDB Atlas ou chaves de API externas.
- **SC-002**: Tempo de feedback do CI otimizado com cache oficial de Go (`setup-go`), Node (`setup-node`) e BuildKit (`type=gha`).
- **SC-003**: Publicação automática e versionada (`:sha-...` + `:latest`) das imagens `api` e `web` no `ghcr.io` após cada merge na `main`.
