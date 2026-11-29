# Research: Armazenamento Automatizado de Queries de Busca

**Feature**: `001-automated-query-storage` | **Date**: 2026-11-28

## 1. Integração com Google Gemini e Structured Outputs

- **Decision**: Isolar toda comunicação com o modelo de linguagem atrás da interface Go `LLMProvider` (definida em `internal/llm/`), com implementação inicial para **Google Gemini** usando `google.golang.org/genai` (ou cliente HTTP oficial da Gemini API) configurado com `ResponseMIMEType: "application/json"` e `ResponseSchema` estrito (`{"queries": ["string"]}`).
- **Rationale**: Atende diretamente aos Princípios II e III da Constituição (desacoplamento de provedores via interface Go e uso obrigatório de *Structured Outputs* via JSON Schema), eliminando falhas de *parsing* de markdown/texto livre e permitindo testes unitários determinísticos com *fakes/mocks* sem chamadas de rede. Substitui o protótipo `ollamago` que estava comentado em [queryGenerator.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/queryGenerator/queryGenerator.go).
- **Alternatives considered**:
  - Manter `ollamago` (Ollama local): rejeitado por divergir da stack obrigatória da Constituição e do PRD (Google Gemini Pro).
  - *Prompting* sem `ResponseSchema` confiando apenas em `json.Unmarshal`: rejeitado por violar a regra de *Structured Outputs* obrigatórios.

## 2. Estratégia de Persistência e Idempotência no MongoDB

- **Decision**: Armazenar cada query como documento independente na coleção dedicada `search_queries` (banco `SneakerDB`), contendo `sneaker_id` (`bson.ObjectID`), `raw_query`, `normalized_query`, `status` (`pending_search` | `executed` | `archived`), `generation_batch_id`, `created_at` e `updated_at`. Criar índice único composto parcial `{ sneaker_id: 1, normalized_query: 1 }` restrito a documentos não arquivados (ou `{ sneaker_id: 1, normalized_query: 1, status: 1 }` / índice único para `status != "archived"` via `partialFilterExpression`) para garantir unicidade atômica sem impedir histórico arquivado em regenerações.
- **Rationale**:
  - Alinha-se à clarificação do usuário (apenas coleção dedicada, sem duplicação no documento do tênis).
  - Garante idempotência no banco via `BulkWrite` / `UpdateOne(..., SetUpsert(true))` usando `(sneaker_id, normalized_query)`.
  - Permite que consultas de Etapa 3 busquem diretamente por `{ sneaker_id, status: "pending_search" }` com índice dedicado `{ sneaker_id: 1, status: 1 }`.
- **Alternatives considered**:
  - Array `search_queries` embutido no documento do tênis: rejeitado na fase de clarificação por dificultar rastreio individual de execução e histórico de *rollback*.
  - Remoção física em regeneração: rejeitada na fase de clarificação em favor de arquivamento (`archived`) para auditoria.

## 3. Atomicidade na Transição de Estado e Isolamento de Falhas

- **Decision**: Processar cada tênis `"pending"` individualmente dentro do lote:
  1. Reivindicar/validar o tênis no estado `"pending"`.
  2. Gerar e validar o JSON de queries via `LLMProvider` (rejeitar se vazio ou inválido antes de tocar no banco).
  3. Normalizar (`strings.TrimSpace`, colapso de espaços internos, `strings.ToLower` para `normalized_query`) e deduplicar em memória.
  4. Caso seja uma regeneração explícita, marcar queries ativas anteriores do `sneaker_id` como `archived`.
  5. Persistir as novas queries via *upsert* idempotente na coleção `search_queries`.
  6. Atualizar o documento do tênis na coleção `shoe` de `"pending"` para `"generated queries"` com filtro condicional `{ _id: sneakerID, status: "pending" }` (ou `UpdateOne` condicional em regeneração).
  - Em caso de falha em qualquer passo antes da conclusão, não gravar queries parciais, manter o tênis em `"pending"` e emitir evento estruturado de falha, prosseguindo para o próximo item do lote.
- **Rationale**: Garante isolamento por tênis (`FR-009`), ausência de gravação parcial (`FR-003`) e compatibilidade tanto com MongoDB standalone quanto com Replica Set/Atlas (sem exigir transações multi-documento obrigatórias em ambiente local simples, mas mantendo operações atômicas por documento e ordem segura de escrita).
- **Alternatives considered**:
  - Transações multi-documento obrigatórias: exigiria Replica Set configurado em todo ambiente local de teste; a ordem *validar → upsert idempotente → transição condicional de status* já garante segurança e recuperabilidade em qualquer topologia MongoDB.

## 4. Reutilização do Código Existente

- **Decision**:
  - Preservar `repository.Connect`, `InsertAny`, `ProjectionAny`, `GetAnyByID` em [repository.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/repository/repository.go), corrigindo o bug de `Disconnect()` (`if client == nil { return nil }`) e adicionando helpers contextuais (`GetCollection` já existe) para índices e operações atômicas.
  - Preservar `models.Tenis` em [models.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/models/models.go) adicionando apenas o modelo `SearchQuery` e constantes de status.
  - Refatorar [prompt.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/promptGenerator/prompt.go) para produzir texto/input agnóstico de SDK (corrigindo a troca de `Category` e `Price` no `fmt.Sprintf`) consumido pelo `LLMProvider`.
  - Refatorar [queryGenerator.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/queryGenerator/queryGenerator.go) e [cmd/searchAgent/main.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/cmd/searchAgent/main.go) para executar o pipeline com `context.Context` e injeção de dependência.
- **Rationale**: Cumpre a diretriz de reutilizar arquivos existentes sem quebrar o que já funciona na Etapa 1 (`cmd/basicCollector`).
