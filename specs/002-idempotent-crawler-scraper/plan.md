# Implementation Plan: Coleta Básica Idempotente (Crawler, Scraper e Persistência)

**Branch**: `002-idempotent-crawler-scraper` | **Date**: 2026-11-28 | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/002-idempotent-crawler-scraper/spec.md)

**Input**: Feature specification from `/specs/002-idempotent-crawler-scraper/spec.md`

## Summary

Refatorar a Etapa 1 (`internal/crawler`, `internal/scraper`, `internal/product`, `repository` e `cmd/basicCollector`) para eliminar estado global mutável, corrigir o acúmulo de callbacks `OnHTML` no `colly.Collector`, substituir `panic` por tratamento explícito de erros com `context.Context`, garantir persistência idempotente (*insert-if-absent* via `$setOnInsert` indexado por URL canônica na coleção `shoe`) e completar as operações CRUD (`UPDATE` e `DELETE` com limpeza de `search_queries` por `sneaker_id`), com suíte de testes unitários (`httptest` + mocks) e de integração MongoDB.

## Technical Context

**Language/Version**: Go `1.25.1` (módulo `sistemaTenis`)  
**Primary Dependencies**: `github.com/gocolly/colly v1.2.0`, `go.mongodb.org/mongo-driver/v2 v2.8.0`, `github.com/joho/godotenv v1.5.1`  
**Storage**: MongoDB (`SneakerDB`, coleção `shoe` com índice único `uniq_shoe_url` em `url` e índice `idx_shoe_status` em `status`)  
**Testing**: `go test` (`net/http/httptest` para Crawler/Scraper sem rede externa, mocks de `ShoeRepository` e integração MongoDB condicional via `MONGOSTRING`)  
**Target Platform**: CLI / Pipeline Worker em Go (Linux/Windows/Docker)  
**Performance Goals**: Rate-limiting configurável no `colly`, deduplicação em memória $O(1)$ de URLs conhecidas e consultas indexadas por `url` e `status`  
**Constraints**: Preservar compatibilidade com `queryGenerator`/`queryStorage` (`SneakerDB.shoe`), descartar HTML bruto imediatamente após extração, zero `panic` em fluxos recuperáveis  
**Scale/Scope**: Limite configurável de páginas por execução (padrão 300), CRUD completo para coleção `shoe`

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I. Qualidade de Código, Entrega Sólida e Concisa**: **PASS** — Elimina variáveis globais mutáveis, callbacks acumulados e `panic`, aplicando structs coesas e retorno explícito de erros.
- **II. Idempotência e Confiabilidade de Pipeline**: **PASS** — Normalização canônica de URLs, índice único `{ url: 1 }`, *upsert* atômico com `$setOnInsert` (`status: "pending"`) e isolamento de falhas por URL.
- **III. Desacoplamento de Provedores e Contratos Claros**: **PASS** — `ShoeRepository` isola persistência e `crawler.Config`/`scraper.Config` desacoplam regras de URL e domínios.
- **IV. Precisão de Dados, Privacidade e Armazenamento Enxuto**: **PASS** — Descarte imediato de HTML bruto após extração; nenhum conteúdo HTML persistido no MongoDB.
- **V. Segurança de Sessão e Observabilidade**: **PASS** — Logs estruturados nas operações de coleta/persistência; escopo sem endpoints HTTP/JWT.
- **VI. Compatibilidade de APIs, Limites de Serviços e Migrações Seguras**: **PASS** — Mantém compatibilidade com `models.Tenis`, `repository` e Etapa 2 (`searchAgent`); documenta plano de rollback dos índices em [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/002-idempotent-crawler-scraper/data-model.md).
- **Portões de Qualidade (Testes)**: **PASS** — Suítes unitárias (`httptest`/mocks) e integração MongoDB planejadas.

## Project Structure

### Documentation (this feature)

```text
specs/002-idempotent-crawler-scraper/
├── plan.md              # This file (/speckit-plan command output)
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
└── contracts/
    └── crawler-scraper-repository.md
```

### Source Code (repository root)

```text
cmd/
└── basicCollector/
    └── main.go                      # Atualizado com context, EnsureIndexes, Crawler/Scraper isolados e tratamento de erros

internal/
├── models/
│   └── models.go                    # Adiciona CreatedAt opcional em Tenis mantendo compatibilidade BSON
├── product/
│   ├── storage.go                   # Interface ShoeRepository + MongoShoeRepository (UpsertBasic, GetByID, ListKnownURLs, Update, DeleteByID, EnsureIndexes)
│   └── storage_test.go              # Testes de validação e integração CRUD/idempotência
├── crawler/
│   ├── collector.go                 # Configuração do colly.Collector por instância
│   ├── parse.go                     # Classificadores padrão (Nike) e NormalizeURL
│   ├── service.go                   # Struct Crawler isolada sem estado global
│   ├── storage.go                   # Métodos internos de registro seguro de URLs na instância
│   ├── visitor.go                   # VisitOnce/ProcessLink como métodos da instância Crawler
│   └── crawler_test.go              # Testes unitários e httptest (idempotência, MaxPages, isolamento entre execuções)
└── scraper/
    ├── collector.go                 # Template de colly.Collector por instância Scraper
    ├── extract.go                   # Extração isolada via c.Clone() e validação obrigatória
    ├── service.go                   # ScrapeAndSave com isolamento de falhas por URL
    └── scraper_test.go              # Testes httptest (sem vazamento de callbacks, falhas isoladas, descarte de HTML)

repository/
└── repository.go                    # Adiciona ConnectWithError(ctx) preservando funções legadas
```

**Structure Decision**: Reutiliza exatamente os pacotes já existentes (`cmd/basicCollector`, `internal/crawler`, `internal/scraper`, `internal/product`, `internal/models`, `repository`) eliminando estado global e completando o CRUD/idempotência.

## Complexity Tracking

Nenhuma violação à Constituição identificada.
