# Pipeline State & Artifact Model: CI/CD (`009-cicd-github-actions`)

**Feature**: `009-cicd-github-actions` | **Date**: 2026-11-29

## 1. Artefatos Publicados (Container Images)

| Imagem | Origem (`Dockerfile`) | Tags Publicadas | Porta / Runtime |
| --- | --- | --- | --- |
| `ghcr.io/<owner>/sistematenis-api` | `./Dockerfile` | `:latest` (main), `:sha-<7chars>`, `:vX.Y.Z` (tags) | `:8080` (Alpine não-root `trainki`, `/app/api` + 5 workers) |
| `ghcr.io/<owner>/sistematenis-web` | `./web/SistemaTenis/Dockerfile` | `:latest` (main), `:sha-<7chars>`, `:vX.Y.Z` (tags) | `:80` (Nginx 1.27 SPA + proxy `/api` + SSE sem buffer) |

## 2. Matriz de Segredos (GitHub Actions Secrets)

| Secret | Obrigatório para | Descrição |
| --- | --- | --- |
| `GITHUB_TOKEN` | `cd.yml` (automático) | Autenticação no GHCR (`packages: write`) |
| `VPS_HOST` | Deploy VPS | IP ou domínio do servidor Linux com Docker Compose |
| `VPS_USER` | Deploy VPS | Usuário SSH (ex.: `ubuntu` ou `deploy`) |
| `VPS_SSH_KEY` | Deploy VPS | Chave privada SSH para acesso ao servidor |
| `VPS_APP_DIR` | Deploy VPS (opcional) | Diretório remoto onde reside `docker-compose.prod.yml` e `.env` (padrão `~/trainki`) |
| `DEPLOY_WEBHOOK_URL` | Deploy PaaS (opcional) | URL secreta de Deploy Hook do Render / Railway / Fly |
| `MONGOSTRING`, `JWT_SECRET`, `GEMINI_API_KEY`, `SERPER_API_KEY` | Ambiente de Produção | Mantidos no `.env` do servidor ou painel do PaaS (nunca no Git) |

## 3. Fluxo de Estados do Pipeline CI/CD

```text
PR / Push ──► [ci.yml: backend-test + frontend-test] ──► [docker-verify] ──► Merge liberado na main
                                                                                  │
Tag v* / Merge na main ──► [cd.yml: build-and-push (GHCR)] ──────────────────────┴──► [deploy condicional: VPS SSH ou Webhook]
```
