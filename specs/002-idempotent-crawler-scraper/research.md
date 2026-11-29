# Research: Coleta Básica Idempotente (Crawler, Scraper e Persistência)

**Feature**: `002-idempotent-crawler-scraper` | **Date**: 2026-11-28

## 1. Isolamento de Estado no Crawler e no Scraper (`colly` / `goquery`)

- **Decision**:
  - Refatorar `internal/crawler` para uma struct `Crawler` com `Config` explícita (`StartURL`, `AllowedDomains`, `MaxPages`, `KnownURLs`, regras `IsNavLink`/`IsProductLink`) e estado interno isolado por instância (`visitedNav`, `products`, `mu`, `navCount`), removendo todas as variáveis globais de pacote.
  - Refatorar `internal/scraper` para uma struct `Scraper` cujo método `ScrapeProduct(ctx, url)` usa `c.Clone()` (ou um novo `colly.Collector` configurado a partir de um template base) para cada URL, garantindo que callbacks `OnHTML` nunca se acumulem nem sobrescrevam dados de produtos anteriores.
- **Rationale**: No código atual, `internal/crawler/service.go` usa variáveis globais (`navLinks`, `productLinks`, `navCount`, `shoeUrlList`) e `internal/scraper/extract.go` registra `c.OnHTML` repetidamente dentro de um loop no mesmo `*colly.Collector`, causando vazamento de estado e múltiplas execuções de callbacks por página.
- **Alternatives considered**:
  - Manter variáveis globais com função `Reset()`: frágil em testes paralelos e sujeito a condições de corrida.

## 2. Normalização Canônica e Idempotência no MongoDB (`shoe`)

- **Decision**:
  - Padronizar `NormalizeURL(raw string)` para remover espaços, eliminar `#fragment`, normalizar esquema/host em minúsculas e remover barra final redundante (exceto raiz).
  - Criar índice único `{ url: 1 }` na coleção `shoe` via `EnsureIndexes(ctx)`.
  - Substituir `InsertOne` em `internal/product/storage.go` por `UpsertBasic(ctx, shoe)` usando `UpdateOne` com `SetUpsert(true)` e **apenas `$setOnInsert`** (`_id`, `url`, `name`, `price`, `category`, `status: "pending"`, `created_at`, `updated_at`), ignorando qualquer alteração caso a `url` já exista (política *insert-if-absent*).
- **Rationale**: Garante idempotência estrita (`SC-001`) conforme clarificação do usuário: reexecuções sobre a mesma URL não criam duplicatas nem sobrescrevem qualquer dado ou status de um tênis já cadastrado; alterações explícitas continuam disponíveis via método dedicado `Update`.
- **Alternatives considered**:
  - `InsertOne` ignorando erro de chave duplicada (`E11000`): não atualizaria alterações de preço/nome nem diferenciaria erro de duplicidade de falhas reais de escrita.

## 3. Tratamento de Erros e CRUD Completo no Repositório

- **Decision**:
  - Evoluir `repository/repository.go` adicionando `ConnectWithError(ctx)` (retornando `error` em vez de `panic` / `return` silencioso quando `.env` falta) e mantendo compatibilidade com `Connect()` para não quebrar callers legados.
  - Criar interface `ShoeRepository` em `internal/product/storage.go` (implementada por `MongoShoeRepository`) com CRUD completo: `EnsureIndexes`, `UpsertBasic` (`CREATE`/`UPSERT`), `GetByID` e `ListKnownURLs` (`READ`), `Update` (`UPDATE`), `DeleteByID` (`DELETE`).
  - Atualizar `cmd/basicCollector/main.go` para usar `context.Context`, tratamento explícito de erros e encerramento limpo com `repository.Disconnect()`.
- **Rationale**: Elimina `panic` em fluxos recuperáveis (Constituição Princípio I), completa o `DELETE` pendente no PRD Seção 3.4 e permite testes unitários determinísticos de `Crawler`/`Scraper`/`Product` sem dependência obrigatória de rede ou MongoDB ativo.
- **Alternatives considered**:
  - Reescrever assinaturas antigas de `repository.go` removendo funções existentes: quebraria compatibilidade retroativa (Constituição Princípio VI).

## 4. Testabilidade Offline (HTTP Test Server + Mocks)

- **Decision**: Testar `Crawler` e `Scraper` com `net/http/httptest.NewServer` servindo páginas HTML locais controladas (testando navegação, limite `MaxPages`, normalização de URLs, extração de seletores, falhas HTTP e ausência de vazamento de estado), além de testes unitários com `fakeShoeRepository` e testes de integração MongoDB protegidos por `MONGOSTRING`.
- **Rationale**: Permite validar 100% do comportamento real de `colly` sem depender de acesso externo a `www.nike.com`.
