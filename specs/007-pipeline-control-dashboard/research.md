# Research: Dashboard de Controle e Tabelas por Estado do Pipeline

**Feature**: `007-pipeline-control-dashboard` | **Date**: 2026-11-28

## 1. Mapeamento das 6 Tabelas na Tela

- **Decisão**: O frontend exibe exatamente 6 tabelas correspondentes aos 5 estados principais do PRD + 1 tabela de Falhas:
  1. `pending` — **Pendentes (Etapa 1 → 2)**
  2. `generated queries` — **Queries Geradas (Etapa 2 → 3)**
  3. `collecting` — **Em Coleta / Extração (Etapa 3)**: inclui `collecting` e `data_extracted` (com badge de subetapa)
  4. `data fully collected` — **Validados & Pontuados (Etapa 4)**: inclui `validating` e `data fully collected` (com badge de subetapa)
  5. `vectorized` — **Vetorizados (Etapa 5)**: inclui `vectorizing` e `vectorized` (com badge de subetapa)
  6. `failed` — **Falhas / Atenção**: inclui `collection_failed`, `validation_failed`, `vectorization_failed`
- **Justificativa**: Alinha-se à escolha do usuário (`Q1: A`) e garante que 100% dos tênis no catálogo sejam visíveis em uma das 6 tabelas e saiam da tabela atual assim que mudarem de grupo.

## 2. Regras de Transição do Rollback Manual ("Voltar processo")

- **Decisão**: Definir tabela explícita de destinos permitidos em `RollbackToStage(ctx, id, targetStatus, reason)`:
  - De `vectorized` / `vectorizing`: para `data fully collected`, `generated queries` ou `pending`
  - De `data fully collected` / `validating`: para `generated queries` ou `pending`
  - De `data_extracted` / `collecting`: para `generated queries` ou `pending`
  - De `generated queries`: para `pending`
  - De `*_failed`: para `data fully collected` (se `vectorization_failed`), `generated queries` ou `pending`
  - De `pending`: não há estado anterior (retorna erro de validação `400`).
- **Limpeza de artefatos ao voltar**:
  - Voltar abaixo de `vectorized` limpa `embedding` e `vectorization_started_at`.
  - Voltar abaixo de `data fully collected` limpa `ratings` e `validation_started_at`.
  - Voltar para `generated queries` ou `pending` limpa `dimensions`, `technical_specs` e `collection_started_at`.
  - Voltar para `pending` também arquiva queries ativas em `search_queries` (via `ArchiveActiveBySneaker`) para regeneração limpa na Etapa 2.

## 3. Proxy Vite e Sessão Cookie HttpOnly

- **Decisão**: Configurar proxy de desenvolvimento no `vite.config.js` (`/api` → `http://localhost:8080`) e usar `credentials: 'include'` no `fetch` e `{ withCredentials: true }` no `EventSource`, preservando o mesmo domínio/origem para cookies `HttpOnly` + `SameSite=Lax`.
