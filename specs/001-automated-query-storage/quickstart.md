# Quickstart & Validation Guide: Armazenamento Automatizado de Queries

**Feature**: `001-automated-query-storage` | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/001-automated-query-storage/spec.md) | **Data Model**: [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/001-automated-query-storage/data-model.md)

## Pré-requisitos

1. Go `1.25.1+` instalado.
2. Instância MongoDB acessível via variável `MONGOSTRING` no arquivo `.env`.
3. Chave de API do Google Gemini configurada via variável `GEMINI_API_KEY` no arquivo `.env` (para execução real em integração; testes unitários usam *mock* de `LLMProvider`).

## Validação Automatizada (Testes Unitários e de Integração)

```powershell
# Executar toda a suíte de testes unitários (sem rede / com mocks de LLMProvider e repositório)
go test ./internal/...

# Executar suíte completa incluindo testes de integração (quando MONGOSTRING estiver configurada)
go test -v ./...
```

### Cenários Validados
1. **Geração e Vínculo (`SC-001`, `SC-004`)**: Tênis `"pending"` recebe queries na coleção `search_queries` com `sneaker_id` válido e avança para `"generated queries"`.
2. **Idempotência (`SC-002`)**: Reexecução sobre o mesmo tênis ou lista com duplicatas normalizadas resulta em 0 documentos duplicados em `search_queries`.
3. **Isolamento de Falhas (`SC-003`)**: Erro ou resposta vazia do `LLMProvider` mantém o tênis em `"pending"` com 0 queries gravadas e não interrompe os demais tênis do lote.
4. **Regeneração / Arquivamento**: Ao regenerar queries para um tênis, documentos anteriores passam para `archived` e apenas os novos permanecem `pending_search`.

## Execução CLI (Etapa 2)

```powershell
# Garantir índices e processar lote de tênis com status "pending"
go run ./cmd/searchAgent
```
