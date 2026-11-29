---
description: "Task list for Otimização de Eficiência e Confiabilidade do Collector Agêntico (Etapa 3)"
---

# Tasks: Otimização de Eficiência e Confiabilidade do Collector Agêntico (Etapa 3)

**Input**: Design documents from `/specs/004-agentic-collector/`  
**Prerequisites**: [plan.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/004-agentic-collector/plan.md) (required), [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/004-agentic-collector/spec.md) (required for user stories), [research.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/004-agentic-collector/research.md), [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/004-agentic-collector/data-model.md), [stage3-contracts.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/004-agentic-collector/contracts/stage3-contracts.md)

**Tests**: Incluídos conforme Portões de Qualidade da Constituição (`go test -race`, `httptest` / `http.RoundTripper` in-memory sem rede externa e validação de *Structured Outputs* JSON Schema).

**Organization**: Tarefas organizadas por User Story (`US1`, `US2`, `US3`) para permitir implementação e validação independentes de cada incremento.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Pode rodar em paralelo (arquivos distintos, sem dependência de tarefas incompletas)
- **[Story]**: User story correspondente (`US1`, `US2`, `US3`)
- Caminhos exatos de arquivos incluídos em todas as descrições

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Preparação e verificação da linha de base dos pacotes `internal/scraper`, `internal/collector`, `internal/llm` e `internal/product`.

- [X] T001 Verificar compilação inicial e suíte base do Collector executando `go test ./internal/collector/... ./internal/llm/... ./internal/scraper/...` a partir de `go.mod`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Evolução retrocompatível dos modelos de domínio (`Tenis`, `SourceEvidence`, `ExtractionEvaluationResult`), interfaces de LLM (`CollectorLLM`) e contratos de persistência MongoDB (`ShoeRepository`) que bloqueiam todas as User Stories.

**⚠️ CRITICAL**: Nenhuma User Story pode iniciar antes da conclusão desta fase.

- [X] T002 Evoluir `internal/models/models.go` adicionando struct `SourceEvidence` (`field`, `source_url`, `snippet` com regra `"Trecho textual curto (máx. 240 caracteres)"`), struct `ExtractionEvaluationResult` (`dimensions`, `technical_specs`, `source_snippets`, `evaluation`) e os campos BSON/JSON opcionais (`omitempty`) em `Tenis`: `ImageURL` (`bson:"image_url,omitempty" json:"image_url,omitempty"`), `SourceSnippets` (`bson:"source_snippets,omitempty" json:"source_snippets,omitempty"`, regra `"Até 8 evidências curtas (field, source_url, snippet <= 240 chars) comprovando os dados extraídos sem armazenar HTML bruto"`) e `TriedURLs` (`bson:"tried_urls,omitempty" json:"tried_urls,omitempty"`, regra `"Lista de URLs já processadas em tentativas anteriores da Etapa 3 para garantir rotação de fontes em retries"`)
- [X] T003 [P] Atualizar a interface `CollectorLLM` e adicionar struct `FetchedSourceInput` (`URL`, `Title`, `CleanText`) com o método unificado `ExtractAndEvaluateSpecs(ctx context.Context, sneaker models.Tenis, pages []FetchedSourceInput) (*models.ExtractionEvaluationResult, error)` em `internal/llm/provider.go`
- [X] T004 Atualizar `ShoeRepository` e `MongoShoeRepository` em `internal/product/storage.go` para: (1) persistir `source_snippets` (normalizados até 8 itens com `snippet <= 240` chars) e `image_url` (apenas se preenchido e não sobrescrevendo imagem existente da Etapa 1) em `SaveExtractedSpecs`; (2) adicionar `ReleaseCollectionClaim(ctx context.Context, sneakerID bson.ObjectID, transientReason string) error` que reverte `"collecting"` → `"generated queries"` mantendo `collection_attempts` inalterado; e (3) atualizar `RollbackCollection` para registrar `triedURLs` via `$addToSet` em `tried_urls` e decidir entre `"generated queries"` (se `< maxRetries`) ou `"collection_failed"` (se `>= maxRetries`)

**Checkpoint**: Modelos, interfaces e persistência prontos — implementação das User Stories pode iniciar.

---

## Phase 3: User Story 1 - Busca Web, Limpeza de Conteúdo e Extração Estruturada (Priority: P1) 🎯 MVP

**Goal**: Pesquisar todas as queries pendentes do tênis (sem corte prematuro na 2ª query), filtrar e ordenar URLs por autoridade técnica antes do download HTTP, extrair texto limpo priorizando tabelas/seções técnicas com validação `Content-Type: text/html`, capturar `image_url` (`og:image`/`twitter:image`) na Etapa 1 com fallback na Etapa 3 e descartar 100% do HTML/texto bruto.

**Independent Test**: Testar isoladamente a extração de `image_url` no Scraper (`internal/scraper/extract_test.go`), o filtro/ranking de domínios e rotação de `tried_urls` (`internal/collector/url_filter_test.go`) e o `PageFetcher` com validação de `Content-Type`, priorização de tabelas técnicas e captura de `og:image` (`internal/collector/fetcher_test.go`).

### Tests for User Story 1

- [X] T005 [P] [US1] Criar testes unitários para extração de `ImageURL` (`meta[property="og:image"]`, `meta[name="twitter:image"]` e fallback vazio sem falha) em `internal/scraper/extract_test.go`
- [X] T006 [P] [US1] Criar testes unitários para filtro de ruído (rejeição de `.pdf`, redes sociais, `/search`, `/categoria/`, `/cart`, `/login`), ranking por Tier de autoridade (Tier 1 reviews técnicos > Tier 2 marcas oficiais > Tier 3 PDPs) e exclusão de `tried_urls` em `internal/collector/url_filter_test.go`
- [X] T007 [P] [US1] Atualizar e expandir testes unitários do `PageFetcher` cobrindo rejeição de `Content-Type` não-HTML (`application/pdf`, `image/jpeg`), priorização de blocos `<table class="specs">` / `<dl>` / `<main>` antes do truncamento em `maxTextBytes` e extração de `ImageURL` (`og:image` `https://`) em `internal/collector/fetcher_test.go`

### Implementation for User Story 1

- [X] T008 [P] [US1] Implementar extração oportunista de `ImageURL` (`meta[property="og:image"]`, `meta[name="twitter:image"]` ou `img` principal com `https://`) em `ExtractProductData` dentro de `internal/scraper/extract.go`
- [X] T009 [P] [US1] Implementar filtro e ranqueador determinístico de URLs candidatas (`FilterAndRankURLs`) com bloqueio de extensões/rotas ruidosas, pontuação por Tier de domínio + relevância do modelo e exclusão de `tried_urls` em `internal/collector/url_filter.go`
- [X] T010 [P] [US1] Evoluir `PageFetcher` em `internal/collector/fetcher.go` adicionando método `FetchPage(ctx context.Context, rawURL string) (*FetchedPage, error)` com validação de `Content-Type` (`text/html` / `application/xhtml+xml`), remoção de ruído periférico (`aside`, `form`, `iframe`, banners), extração priorizada de tabelas/listas técnicas (`table`, `dl`, `[class*="spec"]`, `[class*="ficha"]`, `main`, `article`) antes do limite `maxTextBytes` e captura de `ImageURL` (`og:image` / `twitter:image` `https://`), descartando o DOM/HTML bruto imediatamente

**Checkpoint**: User Story 1 funcional — busca, ranking de domínios, limpeza HTML priorizada e captura de `image_url` operacionais e testados de forma independente.

---

## Phase 4: User Story 2 - Autoavaliação Agêntica Unificada e Rollback Controlado (Priority: P1)

**Goal**: Unificar extração e autoavaliação em 1 única chamada Gemini (`ExtractAndEvaluateSpecs`) com JSON Schema estrito (reduzindo 50% dos tokens e do consumo de RPM), aplicando o critério mínimo de aprovação (`cushioning_technology` + `>= 2` materiais principais + `>= 1` `source_snippet`), persistindo `source_snippets` e `image_url` na aprovação e rotacionando `tried_urls` em caso de rollback de qualidade sem regressão para a Etapa 2.

**Independent Test**: Validar o parser e JSON Schema unificado de `ExtractAndEvaluateSpecs` em `internal/llm/gemini_test.go` e testar o fluxo de aprovação (`"data_extracted"` com `source_snippets` e `image_url`) vs. rollback de qualidade (`"generated queries"` com `tried_urls` atualizadas até `MaxRetries`, seguido de `"collection_failed"` + queries `"archived"`) em `internal/collector/service_test.go`.

### Tests for User Story 2

- [X] T011 [P] [US2] Adicionar testes unitários de contrato JSON Schema e parsing para `ExtractAndEvaluateSpecs` (validação do critério mínimo `cushioning_technology` + 2 materiais + `source_snippets`, truncamento de snippet em `<= 240` chars e rejeição de JSON inválido) em `internal/llm/gemini_test.go`
- [X] T012 [P] [US2] Adicionar testes unitários em `internal/collector/service_test.go` validando: (1) chamada única `ExtractAndEvaluateSpecs` por tênis; (2) persistência de `source_snippets` e fallback de `image_url` apenas quando `sneaker.ImageURL == ""`; e (3) rotação de `tried_urls` em rollback de qualidade sem repetir as 6 URLs da tentativa anterior

### Implementation for User Story 2

- [X] T013 [US2] Implementar `ExtractAndEvaluateSpecs` e `ParseExtractionEvaluationResponse` em `internal/llm/gemini.go` utilizando 1 única chamada Gemini com `ResponseMIMEType: "application/json"`, `ResponseSchema` unificado (`dimensions`, `technical_specs`, `source_snippets`, `evaluation`) e prompt instruindo o critério mínimo de aprovação (`cushioning_technology`, ao menos 2 materiais entre `upper`/`midsole`/`outsole` e ao menos 1 evidência factual em `source_snippets` com `snippet <= 240` caracteres, sem reprovar por ausência de `dimensions` em mm, `outsole_pattern` ou `lining`)
- [X] T014 [US2] Atualizar `ProcessSneaker` em `internal/collector/service.go` para integrar `ExtractAndEvaluateSpecs`, preservar a prioridade de `sneaker.ImageURL` da Etapa 1 (usando `FetchedPage.ImageURL` da fonte de maior score apenas como fallback se vazio), persistir `source_snippets` via `SaveExtractedSpecs` na aprovação e registrar as URLs baixadas em `tried_urls` via `RollbackCollection` na reprovação (arquivando queries via `ArchiveActiveBySneaker` somente ao atingir `"collection_failed"`)

**Checkpoint**: User Stories 1 e 2 completas — extração + avaliação em 1 chamada LLM, `source_snippets`, `image_url` e rollback com rotação de URLs funcionando.

---

## Phase 5: User Story 3 - Idempotência, Resiliência a Cota/Erros Transientes e Escalabilidade Concorrente (Priority: P2)

**Goal**: Executar todas as queries pendentes do tênis sem corte prematuro, proteger o pipeline contra erros transientes (`429 RESOURCE_EXHAUSTED`, `5xx`, timeout de API, `context.Canceled`) liberando o claim para `"generated queries"` sem gastar `collection_attempts`, pausar o lote com evento SSE em caso de erro de cota (`429`) e evitar morte silenciosa de workers em oscilações do banco.

**Independent Test**: Executar `go test -race -count=1 -v ./internal/collector/...` simulando erro `429 RESOURCE_EXHAUSTED` e `context.Canceled` (verificando que `collection_attempts` permanece `0`, queries não são arquivadas e o evento SSE de pausa por cota é emitido), além de verificar que todas as queries pendentes do tênis são consultadas antes do ranking Top `MaxSourcesPerShoe`.

### Tests for User Story 3

- [X] T015 [P] [US3] Adicionar testes unitários e concorrentes (`-race`) em `internal/collector/service_test.go` cobrindo: (1) consulta de todas as queries pendentes do tênis antes do corte em `MaxSourcesPerShoe`; (2) erro `429 RESOURCE_EXHAUSTED` acionando `ReleaseCollectionClaim` (`collection_attempts` intacto) + pausa do lote com evento SSE; e (3) cancelamento de contexto liberando o tênis para `"generated queries"` sem rollback destrutivo

### Implementation for User Story 3

- [X] T016 [US3] Refatorar a coleta de URLs em `ProcessSneaker` dentro de `internal/collector/service.go` para consultar todas as queries pendentes do tênis (removendo o `break` prematuro na 2ª query), aplicar `FilterAndRankURLs` excluindo `sneaker.TriedURLs`, selecionar até `MaxSourcesPerShoe` URLs ranqueadas e baixar páginas em paralelo via `fetchAllBounded`
- [X] T017 [US3] Implementar detecção de erros transientes e de cota (`isQuotaOrRateLimitError`, `isTransientInfraError`) em `internal/collector/service.go` para chamar `ReleaseCollectionClaim` (mantendo `collection_attempts` inalterado e sem arquivar queries), pausar o `CollectorService` emitindo `PipelineEvent` de alerta SSE quando ocorrer `429` e adicionar backoff resiliente no loop de workers em `Run(ctx)`

**Checkpoint**: Todas as User Stories (`US1`, `US2`, `US3`) implementadas, resilientes a falhas de rede/cota e testáveis com `-race`.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Integração das evidências `source_snippets` no prompt do Validador (Etapa 4) para aproveitar o lastro factual coletado, atualização de documentação e validação completa da suíte Go.

- [X] T018 [P] Incluir `sneaker.SourceSnippets` (quando presentes) no contexto de auditoria de `CheckSemanticCohesion` em `internal/llm/gemini.go` para que o Validador da Etapa 4 audite as especificações com base nas evidências coletadas na Etapa 3
- [X] T019 [P] Atualizar `specs/004-agentic-collector/quickstart.md` e `docs/GAP_ANALYSIS.md` documentando a chamada unificada `ExtractAndEvaluateSpecs`, filtro/ranking de domínios, `source_snippets`, captura de `image_url` e proteção contra erros `429`
- [X] T020 Executar validação completa `go build ./...` e `go test -race -count=1 ./internal/scraper/... ./internal/llm/... ./internal/collector/... ./internal/product/... ./internal/validator/...`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: Sem dependências — início imediato.
- **Foundational (Phase 2)**: Depende da Phase 1 — **BLOQUEIA** todas as User Stories (`T002`, `T003`, `T004`).
- **User Story 1 (Phase 3 - P1)**: Depende apenas da Phase 2 (`T005`–`T010` podem rodar em paralelo entre `scraper/extract.go`, `collector/url_filter.go` e `collector/fetcher.go`).
- **User Story 2 (Phase 4 - P1)**: Depende da Phase 2 e integra com `FetchedPage` da US1 (`T011`–`T014`).
- **User Story 3 (Phase 5 - P2)**: Depende da Phase 2 e integra com `FilterAndRankURLs` (US1) e `ProcessSneaker` (US2) (`T015`–`T017`).
- **Polish (Phase 6)**: Depende da conclusão das User Stories 1, 2 e 3 (`T018`–`T020`).

### User Story Dependencies

- **User Story 1 (P1)**: Independente após Phase 2 (`scraper/extract.go`, `collector/url_filter.go`, `collector/fetcher.go`).
- **User Story 2 (P1)**: Usa `FetchedSourceInput` / `FetchedPage` para enviar textos limpos e URLs à chamada única `ExtractAndEvaluateSpecs`.
- **User Story 3 (P2)**: Conecta a busca de todas as queries pendentes + `FilterAndRankURLs` + proteção `429`/`ReleaseCollectionClaim` no worker pool de `internal/collector/service.go`.

### Parallel Opportunities

- Na **Phase 2**: `T002` (`internal/models/models.go`) e `T003` (`internal/llm/provider.go`) podem rodar em paralelo.
- Na **Phase 3 (US1)**: `T005`/`T008` (`internal/scraper/extract*.go`), `T006`/`T009` (`internal/collector/url_filter*.go`) e `T007`/`T010` (`internal/collector/fetcher*.go`) atuam em arquivos totalmente independentes e podem ser executados em paralelo.
- Na **Phase 4 (US2)**: `T011`/`T013` (`internal/llm/gemini*.go`) e `T012` (`internal/collector/service_test.go`) podem rodar em paralelo antes da integração em `T014`.
- Na **Phase 6 (Polish)**: `T018` (`internal/llm/gemini.go`) e `T019` (documentação) podem rodar em paralelo antes de `T020`.

---

## Parallel Example: User Story 1

```bash
# Executar os testes de User Story 1 em paralelo:
Task T005: "Criar testes unitários para extração de ImageURL em internal/scraper/extract_test.go"
Task T006: "Criar testes unitários para filtro de ruído e ranking de domínios em internal/collector/url_filter_test.go"
Task T007: "Atualizar e expandir testes unitários do PageFetcher em internal/collector/fetcher_test.go"

# Executar as implementações de User Story 1 em paralelo (arquivos disjuntos):
Task T008: "Implementar extração oportunista de ImageURL em internal/scraper/extract.go"
Task T009: "Implementar filtro e ranqueador determinístico de URLs candidatas em internal/collector/url_filter.go"
Task T010: "Evoluir PageFetcher com validação Content-Type, tabelas técnicas e ImageURL em internal/collector/fetcher.go"
```

---

## Implementation Strategy

### MVP First (Phase 1 + Phase 2 + User Story 1 & User Story 2)

1. Concluir **Phase 1 (Setup)** e **Phase 2 (Foundational)** (`T001`–`T004`).
2. Concluir **Phase 3 (User Story 1)**: Filtro/ranking de domínios, limpeza HTML priorizada e captura de `image_url` (`T005`–`T010`).
3. Concluir **Phase 4 (User Story 2)**: Chamada única `ExtractAndEvaluateSpecs` (-50% tokens/RPM), persistência de `source_snippets` e rotação de `tried_urls` (`T011`–`T014`).
4. **STOP & VALIDATE**: Rodar `go test -v ./internal/scraper/... ./internal/llm/... ./internal/collector/...`.
5. Concluir **Phase 5 (User Story 3)** e **Phase 6 (Polish)** (`T015`–`T020`) para resiliência contra `429`/erros transientes e integração com o Validador.
