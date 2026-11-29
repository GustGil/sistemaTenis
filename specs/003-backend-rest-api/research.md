# Research: API Backend REST, Autenticação e Controle do Pipeline

**Feature**: `003-backend-rest-api` | **Date**: 2026-11-28

## 1. Framework Web e Separação de Camadas

- **Decision**: Adotar **Golang + Gin** (`github.com/gin-gonic/gin`) estruturado em camadas estritas:
  - **Transporte (`internal/api/handlers`, `internal/api/middleware`)**: apenas *binding* estrito (`ShouldBindJSON` / `ShouldBindQuery`, `DisallowUnknownFields` onde aplicável), validação de entrada e mapeamento de resposta HTTP padronizada.
  - **Aplicação/Domínio (`internal/auth`, `internal/pipeline`, `internal/care`)**: regras de negócio independentes de HTTP.
  - **Persistência (`internal/product`, `internal/queryStorage`, `internal/auth`, `internal/care`)**: interfaces explícitas de repositório isolando o MongoDB.
- **Rationale**: Evita o erro arquitetural clássico de acoplar `mongo.Collection` ou `gin.Context` diretamente em regras de negócio, permitindo testar 100% dos handlers via `httptest` com serviços/repositórios *mockados*.
- **Alternatives considered**:
  - Handlers acessando `repository.GetCollection` diretamente: rejeitado por violar testabilidade e separação de responsabilidades.

## 2. Autenticação JWT em Cookie Seguro

- **Decision**: Usar `github.com/golang-jwt/jwt/v5` (HS256 com `JWT_SECRET` configurável) + `golang.org/x/crypto/bcrypt` (já presente no `go.mod`) para hash de senhas. Emitir o token exclusivamente em cookie `HttpOnly` (`trainki_session`), `SameSite=Lax`, `Path=/`, e `Secure` controlado por ambiente (`COOKIE_SECURE=true` por padrão em produção).
- **Rationale**: Cumpre integralmente o Princípio V da Constituição (proteção contra XSS e CSRF sob mesmo domínio raiz).
- **Alternatives considered**:
  - Retornar JWT no corpo JSON para armazenamento em `localStorage`: rejeitado por violar a Constituição (risco de XSS).

## 3. Controle Idempotente do Pipeline e Streaming SSE

- **Decision**: Implementar `internal/pipeline.Controller` com `sync.Mutex`, estado explícito (`idle` | `running` | `stopping`), `context.CancelFunc` por execução e um `Broker` *pub/sub* com canais bufferizados por assinante SSE (registrados/removidos via `defer Unsubscribe(ch)`).
  - `Start(parentCtx)` quando já `running` retorna estado atual sem lançar segunda goroutine (idempotente).
  - `Stop()` quando `idle` retorna sucesso idempotente sem erro; quando `running`, aciona `cancel()` e sinaliza parada graciosa.
- **Rationale**: Garante exclusividade mútua, cancelamento gracioso no shutdown do servidor HTTP e zero vazamento de goroutines/canais quando clientes SSE desconectam.
- **Alternatives considered**:
  - Variáveis globais booleanas sem mutex ou canal único compartilhado entre clientes SSE: rejeitado por causar *race conditions* e bloqueios entre assinantes.

## 4. Precisão de Filtros e Compatibilidade do Modelo `Tenis`

- **Decision**: Adicionar campos opcionais estruturados em `models.Tenis` (`Brand`, `PriceCents` ou `NumericPrice` e `Ratings` com inteiros `0–100`: `Cushioning`, `Grip`, `Comfort`, `Weight`, `Durability`) preservando todos os campos existentes (`Price string`, `Url`, `Status`, etc.) das Etapas 1 e 2.
- **Rationale**: Atende ao Princípio IV da Constituição (ratings exclusivamente inteiros `0–100` para consultas de intervalo exatas no MongoDB) mantendo 100% de retrocompatibilidade (Princípio VI).
