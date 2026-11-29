# Quickstart: Vetorização e Glossário (Etapa 5)

**Feature**: `006-vectorization-rag-engine`

## Pré-requisitos
- `MONGOSTRING` configurada no `.env`
- `GEMINI_API_KEY` configurada no `.env` (opcionalmente `GEMINI_EMBEDDING_MODEL`, padrão `gemini-embedding-001`)
- Tênis em status `"data fully collected"` produzidos pela Etapa 4 (`cmd/validator`)

## Executar Testes Unitários
```powershell
go test -count=1 ./internal/llm ./internal/glossary ./internal/vectorizer ./internal/product
```

## Executar Worker da Etapa 5
```powershell
go run ./cmd/vectorizer
```
O worker sincroniza o glossário curado `technology_glossary` de forma idempotente e processa em *worker pool* concorrente todos os tênis elegíveis em `"data fully collected"`, transicionando-os para `"vectorized"`.
