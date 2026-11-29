# Implementation Plan: Chat de Recomendação com IA (RAG) e Completude da Seção 3.4

**Branch**: `008-rag-recommendation-chat` | **Date**: 2026-11-28 | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/008-rag-recommendation-chat/spec.md)  
**Input**: Feature specification from `/specs/008-rag-recommendation-chat/spec.md`

## Summary

Implementar o Chat de Recomendação com IA (RAG) previsto na Seção 3.4 e Seção 4.2 do PRD de forma estritamente idempotente, desacoplada e coberta por testes unitários antes de avançar para a próxima etapa: definir o contrato `RecommendationLLM` com *Structured Outputs* (JSON Schema) no `GeminiProvider`, estender `ShoeRepository` com `VectorSearch` (`$vectorSearch` sobre `"vectorized"` com pré-filtros de marca, categoria e preço), criar o serviço `internal/rag` com validação estrita de entrada, filtragem anti-alucinação contra candidatos reais e execução somente-leitura, expor `POST /api/v1/chat/recommendations` protegido por `RequireAuth` (cookie JWT `HttpOnly`), integrar em `cmd/api/main.go` e validar toda a suíte unitária da Seção 3.4.

## Technical Context

**Language/Version**: Go `1.25.1` (módulo `sistemaTenis`)  
**Primary Dependencies**: `github.com/gin-gonic/gin`, `google.golang.org/genai`, `go.mongodb.org/mongo-driver/v2`  
**Storage**: MongoDB Atlas Vector Search (`idx_shoe_embedding` em `shoe` e `idx_glossary_embedding` em `technology_glossary`, `cosine`, `768` dimensões)  
**Testing**: `go test` com mocks/fakes determinísticos para `EmbeddingProvider`, `RecommendationLLM`, `ShoeRepository` e `GlossaryRepository`, além de testes HTTP com `httptest`  
**Target Platform**: API REST (`cmd/api`) + pacotes de domínio (`internal/rag`, `internal/llm`, `internal/product`, `internal/api/handlers`)  
**Constraints**: Operação 100% idempotente e somente leitura no catálogo, zero alucinação de IDs fora do Top-K recuperado, validação estrita antes de acionar IA, proteção via cookie JWT `HttpOnly` (`RequireAuth`)

## Constitution Check

- **I. Qualidade de Código**: **PASS** — Pacote coeso `internal/rag`, binding/validação estrita no Gin, funções curtas com retorno antecipado e erros explícitos.
- **II. Idempotência e Confiabilidade**: **PASS** — Consultas RAG são somente leitura e convergentes; resposta do LLM exige JSON Schema estruturado e validação pós-geração contra os IDs recuperados.
- **III. Desacoplamento de Provedores**: **PASS** — Interfaces `EmbeddingProvider`, `RecommendationLLM`, `ShoeRepository` e `GlossaryRepository`.
- **IV. Precisão de Dados e Armazenamento Enxuto**: **PASS** — Vetor de consulta validado em `768` dimensões finitas (`cosine`), projeção sem `embedding` no retorno.
- **V. Observabilidade e Segurança**: **PASS** — Rota protegida por `RequireAuth` (`HttpOnly` JWT) e logging estruturado do Gin.
- **VI. Compatibilidade e Migrações**: **PASS** — Nenhuma quebra de contrato nos endpoints existentes da Seção 3.4 (Auth, CRUD, Filtros, Comparador, Care Guides); nenhuma alteração destrutiva de schema.

## Project Structure

```text
cmd/api/
└── main.go                                 # Injeta rag.Service + ChatHandler no router Gin

internal/
├── models/models.go                        # Adiciona RecommendationItem e RecommendationSynthesis
├── llm/
│   ├── provider.go                         # Adiciona interface RecommendationLLM
│   ├── gemini.go                           # Implementa RecommendSneakers + ParseRecommendationResponse (JSON Schema)
│   └── gemini_test.go                      # Testes de parsing e validação da síntese estruturada
├── product/
│   └── storage.go                          # Adiciona VectorSearch(ctx, queryVec, filter, limit) em ShoeRepository e MongoShoeRepository
├── rag/
│   ├── doc.go                              # Documentação do pacote
│   ├── service.go                          # RecommendInput.Validate(), Service.Recommend() idempotente e anti-alucinação
│   └── service_test.go                     # Suíte unitária completa (validação, pré-filtros, anti-alucinação, falhas, idempotência)
└── api/handlers/
    ├── chat_handler.go                     # POST /api/v1/chat/recommendations sob grupo protected (RequireAuth)
    └── handlers_test.go                    # Testes HTTP para 401, 400, 200 e propagação de falhas
```

## Complexity Tracking

Nenhuma violação à Constituição detectada.
