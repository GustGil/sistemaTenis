# API & SSE Contracts: Dashboard de Controle (Seção 3.3)

**Feature**: `007-pipeline-control-dashboard` | **Base Path**: `/api/v1/pipeline` (Admin RBAC)

## 1. Endpoints Administrativos Existentes (Preservados)
- `POST /api/v1/pipeline/start` → Inicia o pipeline completo (Etapas 2 → 3 → 4 → 5) de forma idempotente.
- `POST /api/v1/pipeline/stop` → Propaga cancelamento gracioso global.
- `GET /api/v1/pipeline/status` → Retorna `{ state, started_at, last_error }`.
- `GET /api/v1/pipeline/events` → Stream SSE (`event: status`, `event: pipeline`).

## 2. Novos Endpoints Administrativos Granulares
- `GET /api/v1/pipeline/sneakers`
  - **200 OK**: `{ "data": { "items": [...], "counts": { "pending": N, ... } } }`
- `POST /api/v1/pipeline/sneakers/:id/pause`
  - **Body opcional**: `{ "reason": "string" }`
  - **200 OK**: Retorna o tênis atualizado com `paused: true` e emite `PipelineEvent` (`status: "paused"`).
- `POST /api/v1/pipeline/sneakers/:id/resume`
  - **200 OK**: Retorna o tênis atualizado com `paused: false` e emite `PipelineEvent` (`status: "resumed"`).
- `POST /api/v1/pipeline/sneakers/:id/rollback`
  - **Body**: `{ "target_status": "generated queries", "reason": "string" }`
  - **200 OK**: Retorna o tênis atualizado no `target_status` e emite `PipelineEvent` (`status: "rollback:<target_status>"`).
  - **400 Bad Request**: Quando `:id` for inválido ou a transição de volta não for permitida (ex.: tênis em `pending`).
