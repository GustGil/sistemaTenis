---

description: "Task list for RAG Recommendation Chat and PRD Section 3.4 Completion"
---

# Tasks: Chat de Recomendação com IA (RAG) e Completude da Seção 3.4

**Input**: Design documents from `specs/008-rag-recommendation-chat/`  
**Prerequisites**: [plan.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/008-rag-recommendation-chat/plan.md), [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/008-rag-recommendation-chat/spec.md), [research.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/008-rag-recommendation-chat/research.md), [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/008-rag-recommendation-chat/data-model.md), [stage34-rag-contracts.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/008-rag-recommendation-chat/contracts/stage34-rag-contracts.md)

**Tests**: Obrigatórios conforme solicitação do usuário e Constituição (testes unitários determinísticos de entrada, parsing JSON Schema, `$vectorSearch`, anti-alucinação, idempotência e contratos HTTP/Auth antes de avançar para a próxima etapa).

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode rodar em paralelo
- **[Story]**: User story correspondente (`US1`, `US2`, `US3`)

---

## Phase 1: Setup (Shared Infrastructure)

- [X] T001 Criar estrutura do pacote `internal/rag/` com `doc.go` conforme `plan.md`

---

## Phase 2: Foundational (Blocking Prerequisites)

- [X] T002 Evoluir `internal/models/models.go` adicionando `RecommendationItem` e `RecommendationSynthesis`
- [X] T003 [P] Definir interface `RecommendationLLM` (`RecommendSneakers`) em `internal/llm/provider.go`
- [X] T004 Estender `ShoeRepository` e `MongoShoeRepository` em `internal/product/storage.go` com `VectorSearch(ctx, queryVector, filter, limit)` (atualizando stubs em testes existentes)

**Checkpoint**: Fundação de contratos e busca vetorial pronta — User Stories podem iniciar.

---

## Phase 3: User Story 1 - Recomendação Conversacional Fundamentada via RAG (Priority: P1) 🎯 MVP

**Goal**: Gerar síntese estruturada (JSON Schema) no `GeminiProvider` e orquestrar o fluxo RAG idempotente e anti-alucinação em `internal/rag/service.go`.

- [X] T005 [P] [US1] Implementar `GeminiProvider.RecommendSneakers` e `ParseRecommendationResponse` (JSON Schema estrito) em `internal/llm/gemini.go`
- [X] T006 [P] [US1] Adicionar testes unitários de parsing e rejeição de resposta inválida em `internal/llm/gemini_test.go`
- [X] T007 [US1] Implementar `RecommendInput.Validate()`, `Service.Recommend()` (idempotente, somente leitura, filtragem anti-alucinação de IDs e fallback resiliente do glossário) em `internal/rag/service.go`
- [X] T008 [US1] Criar testes unitários determinísticos em `internal/rag/service_test.go` cobrindo fluxo RAG completo, zero candidatos sem chamada LLM, filtragem de IDs alucinados, fallback de glossário e idempotência (`0` mutações)

**Checkpoint**: Núcleo RAG (`US1`) funcional e validado por testes unitários antes de expor HTTP.

---

## Phase 4: User Story 2 - Pré-filtros Estruturados, Endpoint Protegido e Validação HTTP (Priority: P2)

**Goal**: Expor `POST /api/v1/chat/recommendations` protegido por `RequireAuth` (cookie JWT `HttpOnly`), com binding/validação estrita de pré-filtros e propagação controlada de falhas.

- [X] T009 [US2] Implementar `ChatHandler` (`POST /api/v1/chat/recommendations` no grupo `protected`) em `internal/api/handlers/chat_handler.go`
- [X] T010 [P] [US2] Adicionar testes unitários HTTP em `internal/api/handlers/handlers_test.go` cobrindo `401 Unauthorized`, `400 Bad Request` (mensagem vazia, preço invertido `min > max`, `top_k` inválido), `200 OK` (usuário `user` e `admin` com pré-filtros) e propagação de erro de provedor
- [X] T011 [US2] Integrar `rag.Service` e `ChatHandler` no bootstrap da API em `cmd/api/main.go`

---

## Phase 5: User Story 3 & Polish - Validação Completa da Seção 3.4 e Documentação

- [X] T012 [US3] Executar `go build ./...` e `go test -count=1 ./...` validando toda a suíte unitária da Seção 3.4 (`auth`, `product`, `care`, `rag`, `llm`, `api/handlers`)
- [X] T013 [P] Atualizar `docs/GAP_ANALYSIS.md` marcando **Chat de Recomendação com IA (RAG)** como `[Implementado]`
