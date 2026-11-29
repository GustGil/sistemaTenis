# API Contracts: Backend REST, Auth & Pipeline SSE

**Feature**: `003-backend-rest-api` | **Base Path**: `/api/v1`

## Envelope Padrão de Resposta

- **Sucesso**: `{"data": <payload>, "meta": <opcional>}`
- **Erro**: `{"error": {"code": "<CODE>", "message": "<mensagem legível>"}}`

## 1. Saúde e Autenticação
- `GET /health` → `200 OK` (`{"status":"ok","database":"up"}` ou `503` se MongoDB indisponível).
- `POST /api/v1/auth/register` → Body: `{"name","email","password"}` → `201 Created` (retorna usuário sem `password_hash`; `409 Conflict` se e-mail já existir).
- `POST /api/v1/auth/login` → Body: `{"email","password"}` → `200 OK` + `Set-Cookie: trainki_session=<jwt>; HttpOnly; SameSite=Lax; Path=/` (`Secure` configurável).
- `POST /api/v1/auth/logout` → `200 OK` + limpa cookie `trainki_session` (idempotente).
- `GET /api/v1/auth/me` *(Protegida)* → `200 OK` com dados do usuário autenticado.

## 2. Catálogo, Comparador e CRUD de Tênis
- `GET /api/v1/sneakers` → Query params: `page`, `limit`, `category`, `brand`, `min_price_cents`, `max_price_cents`, `min_cushioning`, `min_grip`, `min_comfort`, `min_weight`, `min_durability` (ratings `0–100`) → `200 OK` paginado.
- `GET /api/v1/sneakers/:id` → `200 OK` (`400` se ID inválido, `404` se inexistente).
- `GET /api/v1/sneakers/compare?ids=id1,id2,...` → exige `>= 2` IDs distintos → `200 OK` com lista dos modelos e `winners` por atributo (`cushioning`, `grip`, `comfort`, `weight`, `durability`).
- `POST /api/v1/sneakers` *(Protegida `admin`)* → criação idempotente (`201 Created` quando novo; `200 OK` com registro existente se a URL canônica já estiver cadastrada) → `403` se `role != "admin"`.
- `PUT /api/v1/sneakers/:id` *(Protegida `admin`)* → atualização validada (`ratings` `0–100`) → `200 OK` (`403` se `role != "admin"`).
- `DELETE /api/v1/sneakers/:id` *(Protegida `admin`)* → remoção física + limpeza de `search_queries` por `sneaker_id` → `200 OK` / `404` (`403` se `role != "admin"`).

## 3. Pipeline & SSE *(Todas Protegidas `admin`)*
- `POST /api/v1/pipeline/start` → `200 OK` (`{"state":"running","already_running":bool}`) — idempotente.
- `POST /api/v1/pipeline/stop` → `200 OK` (`{"state":"idle","already_stopped":bool}`) — idempotente.
- `GET /api/v1/pipeline/status` → `200 OK` com estado atual do controller.
- `GET /api/v1/pipeline/events` → `text/event-stream` (SSE) emitindo eventos JSON `PipelineEvent`.

## 4. Guias de Cuidados
- `GET /api/v1/care-guides` → Query opcional `?material=knit` → `200 OK`.
