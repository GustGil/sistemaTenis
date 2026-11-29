# Research: Vetorização e Indexação Vetorial (Etapa 5)

**Feature**: `006-vectorization-rag-engine` | **Date**: 2026-11-28

## 1. Modelo de Embeddings e Dimensionalidade (`768`)

- **Decisão**: Utilizar o SDK oficial `google.golang.org/genai` já presente em `go.mod` através do método `Models.EmbedContent` com modelo padrão `gemini-embedding-001` (configurável via `GEMINI_EMBEDDING_MODEL`) e `OutputDimensionality = 768` em `EmbedContentConfig`.
- **Justificativa**: A Constituição (Princípio IV e Restrições Arquiteturais) e o PRD (Seção 4.2) exigem exatamente `768` dimensões com métrica `cosine` no MongoDB Atlas Vector Search. Validar explicitamente `len(vec) == 768` e finitude (`!math.IsNaN`, `!math.IsInf`) após a resposta garante conformidade independentemente do provedor injetado.

## 2. Representação Textual Canônica e Idempotência

- **Decisão**: Construir texto canônico determinístico (`BuildSneakerEmbeddingText`) combinando nome, marca, categoria, tecnologia de amortecimento, padrão de solado, materiais por parte, dimensões disponíveis (`> 0`) e os 5 ratings (`0–100`). Para `technology_glossary`, combinar `domain`, `name` e `description`, acompanhado de um `content_hash` SHA-256 para pular re-vetorização de entradas inalteradas em execuções repetidas.
- **Justificativa**: Garante que a mesma entrada produza sempre o mesmo texto e evita chamadas redundantes de embedding em sincronizações idempotentes do glossário.

## 3. Máquina de Estados, Concorrência e Rollback

- **Decisão**:
  - `ClaimNextForVectorization(ctx, leaseTTL)` reivindica atomicamente documentos com `status == "data fully collected"` ou `status == "vectorizing"` cujo `vectorization_started_at` expirou (`< now - leaseTTL`).
  - Sucesso via `SaveVectorizedEmbedding(ctx, sneakerID, embedding)` persiste `embedding` (768 floats), `updated_at` e transiciona para `"vectorized"`, limpando `last_vectorization_error` e `vectorization_started_at`.
  - Falha via `RollbackVectorization(ctx, sneakerID, reason, maxRetries)` incrementa `vectorization_attempts`, registra `last_vectorization_error` e retorna para `"data fully collected"` se `attempts < maxRetries` (padrão `3`), ou transiciona para `"vectorization_failed"` ao atingir `maxRetries`, sem gravar vetor parcial.

## 4. Índices do MongoDB Atlas Vector Search

- **Decisão**: Modelar especificações declarativas de índice vetorial (`VectorIndexDefinition`) para `shoe` (`idx_shoe_embedding`, campo `embedding`, `numDimensions: 768`, `similarity: "cosine"`, com campos `filter` em `status`, `category`, `brand`, `price_cents`) e `technology_glossary` (`idx_glossary_embedding`, campo `embedding`, `numDimensions: 768`, `similarity: "cosine"`, filtro em `domain`), além de um construtor de estágio `$vectorSearch` reutilizável.
- **Justificativa**: Ambientes MongoDB locais/testes sem `mongot` (Atlas Search) não suportam comandos `createSearchIndexes`, portanto a definição declarativa + tentativa opcional tolerante a ambientes locais mantém 100% de compatibilidade com testes e produção no Atlas.
