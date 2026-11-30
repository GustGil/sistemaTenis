# Research: Pipeline de CI/CD com GitHub Actions e GHCR

**Feature**: `009-cicd-github-actions` | **Date**: 2026-11-29

## 1. Motor de CI/CD e Estratégia de Execução de Testes Offline

- **Decision**: Utilizar **GitHub Actions** com dois workflows separados (`ci.yml` e `cd.yml`), executando `go test -race -short -count=1 ./...` no backend e `npm test && npm run lint && npm run build` no frontend.
- **Rationale**:
  - Os testes de integração MongoDB em `internal/product/storage_test.go` e `internal/queryStorage/repository_test.go` já respeitam `testing.Short()`, permitindo que o CI valide todos os 20 pacotes Go com detector de race condition (`-race`) em segundos e sem precisar expor credenciais do MongoDB Atlas em PRs externos.
  - O frontend já possui `node --test`, `oxlint` e `vite build` configurados em `web/SistemaTenis/package.json`.
- **Alternatives considered**:
  - Subir um container MongoDB no CI para rodar testes de integração em todo PR: descartado nesta fase porque os testes usam índice `$vectorSearch` do Atlas e o modo `-short` já cobre 100% das regras de negócio via repositórios fake.

## 2. Registry de Containers: GHCR (`ghcr.io`) vs Docker Hub

- **Decision**: Publicar imagens no **GitHub Container Registry (`ghcr.io`)** usando `GITHUB_TOKEN` com permissão `packages: write`.
- **Rationale**: Elimina criação e rotação manual de tokens do Docker Hub, mantém as imagens sob a mesma conta GitHub (`GustGil`) e integra nativamente com `docker/metadata-action` e cache BuildKit `type=gha`.
- **Alternatives considered**:
  - Docker Hub: exige `DOCKERHUB_USERNAME` e `DOCKERHUB_TOKEN` extras e possui limites de pull anônimo mais restritivos.

## 3. Estratégia de Deploy Condicional (`VPS SSH` vs `PaaS Webhook`)

- **Decision**: Implementar o job `deploy` no `cd.yml` de forma **condicional aos Secrets cadastrados** (`VPS_HOST` para deploy via SSH com `docker-compose.prod.yml`, ou `DEPLOY_WEBHOOK_URL` para PaaS como Render/Railway), mantendo o push para o GHCR funcional mesmo antes de configurar o servidor final.
- **Rationale**: Permite que o usuário comece imediatamente com CI + publicação de imagens no GHCR e ative o CD automático no servidor assim que provisionar a VPS ou PaaS, sem precisar editar o workflow novamente.
