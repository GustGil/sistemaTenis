# Implementation Plan: Vetorização e Indexação Vetorial (Etapa 5)

**Branch**: `006-vectorization-rag-engine` | **Date**: 2026-11-28 | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/006-vectorization-rag-engine/spec.md)  
**Input**: Feature specification from `/specs/006-vectorization-rag-engine/spec.md`

## Summary

Implementar a Etapa 5 do PRD construindo o pipeline idempotente e escalável de vetorização semântica (`768` dimensões, métrica `cosine`) para tênis em status `"data fully collected"` e para o glossário curado `technology_glossary`, através de uma interface desacoplada `EmbeddingProvider` (implementada via Google Gemini Embeddings `gemini-embedding-001` com `OutputDimensionality = 768`), validação estrita de dimensionalidade e finitude, reivindicação atômica com *lease* expirável (`"data fully collected"` → `"vectorizing"` → `"vectorized"`), *worker pool* concorrente com *rollback* limitado (`MaxRetries = 3`), emissão de eventos `PipelineEvent`, definição verificável de índices do MongoDB Atlas Vector Search (`$vectorSearch`) e CLI/worker `cmd/vectorizer/main.go`.

## Technical Context

**Language/Version**: Go `1.25.1` (módulo `sistemaTenis`)  
**Primary Dependencies**: `google.golang.org/genai` (`EmbedContent` com `OutputDimensionality: 768`), `go.mongodb.org/mongo-driver/v2`, `github.com/joho/godotenv`  
**Storage**: MongoDB (`SneakerDB`: coleções `shoe` e `technology_glossary`, índices vetoriais Atlas Search `cosine` `768d`)  
**Testing**: `go test` com mocks/fakes de `EmbeddingProvider`, `ShoeRepository` e `GlossaryRepository`  
**Target Platform**: Worker/CLI (`cmd/vectorizer`) + pacotes reutilizáveis (`internal/vectorizer`, `internal/glossary`, `internal/llm`, `internal/product`)  
**Constraints**: Vetores estritamente com `768` dimensões finitas (`[]float32` / `[]float64`), reivindicação atômica, *upsert* idempotente por chave canônica no glossário, limite `MaxRetries = 3`

## Constitution Check

- **I. Qualidade de Código**: **PASS** — Pacotes coesos (`internal/glossary`, `internal/vectorizer`), funções puras para construção de texto canônico e validação de vetor, tratamento explícito de erros.
- **II. Idempotência e Confiabilidade**: **PASS** — `ClaimNextForVectorization` atômico por *lease*, *upsert* idempotente no glossário pela chave canônica `slug` + hash de conteúdo para evitar revetorização redundante, *rollback* limitado (`MaxRetries = 3`) sem vetores parciais.
- **III. Desacoplamento de Provedores**: **PASS** — Interface `EmbeddingProvider` em `internal/llm/provider.go`.
- **IV. Precisão de Dados e Armazenamento Enxuto**: **PASS** — Validação estrita de `768` dimensões finitas; nenhum payload HTML/texto bruto persistido.
- **V. Observabilidade**: **PASS** — Emissão de `PipelineEvent` para início, transição para `"vectorized"`, sincronização do glossário e falhas/retentativas.
- **VI. Compatibilidade e Migrações**: **PASS** — Campos estritamente aditivos em `Tenis`; coleção `technology_glossary` e índices vetoriais documentados com plano de rollback em [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/006-vectorization-rag-engine/data-model.md).

## Project Structure

```text
cmd/
└── vectorizer/
    └── main.go                      # CLI/worker da Etapa 5 (sincroniza glossário + vetoriza tênis)

internal/
├── models/
│   └── models.go                    # Adiciona StatusVectorizing, StatusVectorized, StatusVectorizationFailed, campos de vetor/tentativa em Tenis e TechnologyGlossaryEntry
├── llm/
│   ├── provider.go                  # Adiciona interface EmbeddingProvider (EmbedText)
│   ├── gemini.go                    # Implementa EmbedText com OutputDimensionality=768 (gemini-embedding-001) e ValidateEmbedding
│   └── gemini_test.go               # Testes de validação de vetor (768d, NaN/Inf, vazio)
├── product/
│   └── storage.go                   # Adiciona ClaimNextForVectorization, SaveVectorizedEmbedding, RollbackVectorization e BuildVectorSearchStage
├── glossary/
│   ├── seed.go                      # Base curada e versionada do glossário (materiais, amortecimento, aderência, conforto, peso, durabilidade)
│   ├── repository.go                # GlossaryRepository + MongoGlossaryRepository (EnsureIndexes, UpsertEntry, ListAll, VectorSearch)
│   └── service_test.go              # Testes unitários de idempotência e seed do glossário
└── vectorizer/
    ├── canonical.go                 # BuildSneakerEmbeddingText e BuildGlossaryEmbeddingText (determinísticos)
    ├── vector_index.go              # Definições verificáveis de índices Atlas Vector Search (cosine, 768d)
    ├── service.go                   # Worker pool concorrente, sincronização do glossário, rollback limitado e PipelineEvent
    └── service_test.go              # Testes unitários e concorrentes de vetorização, glossário, rollback e idempotência
```

## Complexity Tracking

Nenhuma violação à Constituição detectada; nenhuma justificativa adicional necessária.
