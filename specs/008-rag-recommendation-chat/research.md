# Research: Chat de Recomendação com IA (RAG) e Seção 3.4

**Feature**: `008-rag-recommendation-chat` | **Date**: 2026-11-28

## 1. Estágio `$vectorSearch` com Pré-filtros em `shoe`

- **Decisão**: Em `MongoShoeRepository.VectorSearch`, construir o estágio `$vectorSearch` apontando para o índice `idx_shoe_embedding` (`path: "embedding"`, `numCandidates: limit * 10`, `limit: limit`), aplicando `filter` com `"status": models.StatusVectorized` obrigatório e combinando filtros opcionais (`category`, `brand`, `price_cents` `$gte`/`$lte`) definidos em `idx_shoe_embedding` (`internal/vectorizer/vector_index.go`), seguido de `$project: { embedding: 0 }`.
- **Justificativa**: Todos os campos de pré-filtro (`status`, `category`, `brand`, `price_cents`) já foram declarados como campos `filter` em `DefaultVectorIndexDefinitions()` na Etapa 5.

## 2. Síntese Estruturada Anti-Alucinação

- **Decisão**: O método `RecommendSneakers` retorna `RecommendationSynthesis` (`answer` + `recommendations: [{ sneaker_id, justification }]`) via *Structured Outputs* JSON Schema. Após o parsing, o `rag.Service` cruza cada `sneaker_id` com o mapa dos candidatos retornados pelo `$vectorSearch`, descartando qualquer ID inexistente e hidratando `name`, `brand`, `category`, `price`, `price_cents` e `ratings` diretamente dos documentos reais do banco.
- **Justificativa**: Garante **SC-001** (0% de alucinação de modelos ou ratings inexistentes).

## 3. Idempotência e Resiliência

- **Decisão**: O serviço RAG é 100% *stateless* e somente leitura sobre o catálogo. Requisições idênticas não criam nem alteram documentos no MongoDB. Se `shoeRepo.VectorSearch` retornar 0 candidatos, o serviço retorna imediatamente uma resposta explicativa sem gastar chamada ao LLM. Se `glossaryRepo.VectorSearch` falhar ou retornar vazio enquanto houver tênis candidatos, o serviço prossegue com os tênis recuperados.
