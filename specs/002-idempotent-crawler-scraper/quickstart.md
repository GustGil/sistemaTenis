# Quickstart & Validation Guide: Coleta Básica Idempotente

**Feature**: `002-idempotent-crawler-scraper` | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/002-idempotent-crawler-scraper/spec.md) | **Data Model**: [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/002-idempotent-crawler-scraper/data-model.md)

## Pré-requisitos

1. Go `1.25.1+` instalado.
2. Instância MongoDB acessível via `MONGOSTRING` no `.env` (opcional para testes unitários/HTTP locais; obrigatória para testes de integração MongoDB e execução do `basicCollector`).

## Validação Automatizada

```powershell
# Testes unitários e HTTP locais (httptest) de crawler, scraper e product
go test -v ./internal/crawler/... ./internal/scraper/... ./internal/product/...

# Suíte completa do repositório (incluindo integração MongoDB quando MONGOSTRING estiver configurada)
go test -count=1 -v ./...
```

### Cenários Validados
1. **Crawler Isolado (`SC-001`, `SC-004`)**: Descoberta com `httptest`, normalização de URL, limite `MaxPages`, exclusão de `KnownURLs` e zero vazamento de estado entre execuções sequenciais.
2. **Scraper Limpo e Validado (`SC-002`, `SC-004`)**: Extração via `httptest` sem acúmulo de callbacks entre URLs, rejeição de produto sem nome e isolamento de erro HTTP no lote.
3. **CRUD e Idempotência no Repositório (`SC-001`, `SC-003`)**: `UpsertBasic` repetido na mesma URL mantém 1 único documento preservando integralmente os campos e `status` existentes; `GetByID`, `Update` e `DeleteByID` (incluindo limpeza de `search_queries` por `sneaker_id`) funcionam com erro explícito para ID inexistente.

## Execução CLI (Etapa 1)

```powershell
go run ./cmd/basicCollector
```
