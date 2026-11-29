# Implementation Plan: API Backend REST, Autenticação e Controle do Pipeline

**Branch**: `003-backend-rest-api` | **Date**: 2026-11-28 | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/003-backend-rest-api/spec.md)

**Input**: Feature specification from `/specs/003-backend-rest-api/spec.md`

## Summary

Construir a API Web em **Golang + Gin** seguindo arquitetura em camadas estrita (`handlers/middlewares` → `services` → `repositories`), entregando autenticação JWT em cookies `HttpOnly`/`Secure`/`SameSite=Lax`, catálogo paginado com filtros combinados (categoria, marca, faixa de preço e ratings inteiros `0–100`), comparador lado a lado, CRUD idempotente reutilizando `product.ShoeRepository`, controle operacional idempotente (`start`/`stop`) com streaming SSE em tempo real e módulo de guias de cuidados + healthcheck.

## Technical Context

**Language/Version**: Go `1.25.1` (módulo `sistemaTenis`)  
**Primary Dependencies**: `github.com/gin-gonic/gin`, `github.com/golang-jwt/jwt/v5`, `golang.org/x/crypto/bcrypt`, `go.mongodb.org/mongo-driver/v2`, `github.com/joho/godotenv`  
**Storage**: MongoDB (`SneakerDB`), coleções `shoe` (existente, evoluída), `search_queries` (existente), `users` (nova) e `care_guides` (nova)  
**Testing**: `go test` com `net/http/httptest` para todos os handlers/middlewares/SSE e fakes de repositórios/serviços (zero dependência de rede externa nos testes unitários)  
**Target Platform**: Servidor HTTP em Go (`cmd/api`) pronto para Docker  
**Performance Goals**: Paginação limitada (máx. 100 itens/página), índices compostos em filtros de catálogo e broadcast SSE não-bloqueante por assinante  
**Constraints**: Binding estrito na borda, ratings inteiros `0–100`, cookies `HttpOnly`/`Secure`/`SameSite=Lax`, idempotência em `start`/`stop`/`logout`/gravação, zero estado global mutável  
**Scale/Scope**: API Core (Fase 2 + Controle/SSE + Cuidados); Chat RAG reservado para entrega pós-vetorização

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I. Qualidade de Código, Entrega Sólida e Concisa**: **PASS** — Separação estrita transporte/domínio/persistência, binding Gin na borda e tratamento explícito de erros.
- **II. Idempotência e Confiabilidade de Pipeline**: **PASS** — `Start`/`Stop`, `Logout` e `UpsertBasic` idempotentes; `Controller` com mutex e contexto cancelável.
- **III. Desacoplamento de Provedores e Contratos Claros**: **PASS** — Handlers dependem de interfaces de serviço/repositório; `pipeline.Controller` desacoplado de `http.ResponseWriter`.
- **IV. Precisão de Dados, Privacidade e Armazenamento Enxuto**: **PASS** — Ratings validados e armazenados como inteiros `0–100`; `price_cents` em `int64`.
- **V. Segurança de Sessão e Observabilidade em Tempo Real**: **PASS** — JWT em cookie `HttpOnly`/`Secure`/`SameSite=Lax`; SSE transmitindo `PipelineEvent` estruturados.
- **VI. Compatibilidade de APIs, Limites de Serviços e Migrações Seguras**: **PASS** — Preserva coleções e contratos das Features `001` e `002`; plano de rollback documentado em [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/003-backend-rest-api/data-model.md).

## Project Structure

### Documentation (this feature)

```text
specs/003-backend-rest-api/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
└── contracts/
    └── openapi-summary.md
```

### Source Code (repository root)

```text
cmd/
└── api/
    └── main.go                      # Composition root + http.Server com graceful shutdown

internal/
├── models/
│   └── models.go                    # Adiciona Ratings (0-100), Brand, PriceCents, User, CareGuide
├── product/
│   └── storage.go                   # Estende ShoeRepository com ListFiltered e FindByIDs
├── auth/
│   ├── repository.go                # UserRepository + MongoUserRepository (índice único email)
│   ├── service.go                   # Hash bcrypt, geração/validação JWT
│   └── service_test.go
├── care/
│   ├── repository.go                # CareGuideRepository + MongoCareRepository
│   └── service.go
├── pipeline/
│   ├── controller.go                # Controller idempotente (Start/Stop/Status) + Broker SSE
│   └── controller_test.go
└── api/
    ├── response.go                  # Envelope JSON padrão e mapeamento de erros
    ├── router.go                    # Registro de rotas /health e /api/v1/*
    ├── middleware/
    │   ├── auth.go                  # Validação de JWT em cookie HttpOnly + RequireAdmin (RBAC 401/403)
    │   └── auth_test.go
    └── handlers/
        ├── auth_handler.go
        ├── sneaker_handler.go
        ├── pipeline_handler.go
        ├── care_handler.go
        ├── health_handler.go
        └── handlers_test.go
```

**Structure Decision**: Mantém o layout modular em `cmd/` e `internal/`, separando claramente transporte (`internal/api/`), domínio (`internal/auth`, `internal/pipeline`, `internal/care`) e persistência (`internal/product`, `internal/auth`, `internal/care`).

## Complexity Tracking

Nenhuma violação à Constituição identificada.
