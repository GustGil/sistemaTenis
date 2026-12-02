# Research & Architectural Decisions: 010-rag-modalities-admin-evolution

**Date**: 2026-12-02 | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/010-rag-modalities-admin-evolution/spec.md)

## 1. Extração Enriquecida & Fila de Verificação Humana (RF01, RF02)

- **Decision**: Estender o *Structured Output* do Gemini na Etapa 3 (`ExtractAndEvaluateSpecs`) para capturar `editorial_description`, `ideal_for`, `modalities` (lista normalizada contra enumeração canônica de 7 modalidades) e `athletes` (`athlete_name`, `sport_or_category`, `photo_url`), e introduzir o status `HUMAN_VERIFICATION` na Etapa 4 (`validator`) com `conflict_reason` persistido no documento `shoe`.
- **Rationale**: Reutiliza exatamente o pipeline assíncrono existente (`collector` → `validator` → `vectorizer`), mantendo idempotência por URL canônica e isolamento absoluto de itens retidos (nem `ListFiltered` público nem `$vectorSearch` incluem `status: "HUMAN_VERIFICATION"`).
- **Alternatives considered**: Criar uma coleção separada `shoe_quarantine` — rejeitada porque duplicaria índices de URL única e complicaria o rollback/re-enfileiramento atômico no MongoDB.

## 2. Busca por Modalidade & Compatibilidade de Rotas (RF03)

- **Decision**: Estender `GET /api/v1/sneakers` com parâmetros `?modality=<slug>&search=<termo>` (mantendo todos os filtros existentes) e adicionar `GET /api/v1/sneakers/modalities` retornando as 7 modalidades canônicas com contagem agregada de tênis validados (`vectorized`).
- **Rationale**: Atende integralmente ao Princípio VI da Constituição (compatibilidade retroativa das APIs públicas sem criar rotas paralelas `/api/shoes`).
- **Alternatives considered**: Expor `/api/shoes` separado — descartado na fase de clarificação (Q2: Opção A).

## 3. Comparador Lado a Lado, Vencedor e Pares Sugeridos (RF04)

- **Decision**: Evoluir `POST /api/v1/sneakers/compare` e `ComparePage.jsx` para suportar de 2 a 4 tênis em colunas lado a lado, adicionando cálculo de vencedor geral (maior média ponderada/contagem de vitórias em atributos), selo `"Melhor Escolha"`, bloco `"Tênis ideal para..."` (`ideal_for`), vencedor por atributo técnico (incluindo estabilidade, retorno de energia, drop, peso, amortecimento, durabilidade e preço) e campo `suggested_pairs` no payload de comparação.
- **Rationale**: Preserva o fluxo da Arena existente (`trainki_compare_items`), entrega destaque visual imediato do vencedor e orienta novas comparações sem exigir nova rota.
- **Alternatives considered**: Restringir estritamente a 1v1 — descartado na fase de clarificação (Q3: Opção A).

## 4. Motor RAG Multi-Turno, Rewriting, Threshold, Cardinalidade e Bônus Comercial (RF05, RF06, RF07, RF09)

- **Decision**:
  - Persistir sessões e turnos nas coleções `chat_sessions` e `chat_turns`, exigindo usuário autenticado (Q1: Opção A).
  - Quando a mensagem inicial for ampla/vaga e a sessão ainda não tiver passado por qualificação, executar **no máximo 1 rodada consolidada** de 2–3 perguntas curtas (Q4: Opção A).
  - Para buscas completas (ou após qualificação / pedido direto), executar query rewriting via `LLMProvider` considerando histórico recente + extração de metadados (`modality`, `brand`, `max_price_cents`, `weight`, `drop`).
  - Ler `system_settings` do MongoDB a cada requisição (sem cache longo ou com invalidação imediata ao salvar no admin) para obter `similarity_threshold` (padrão `0.70`) e `commercial_priorities` (regras de marca).
  - Calcular `adherence_pct` (0–100) exclusivamente sobre a compatibilidade técnica/similaridade vetorial; aplicar o bônus comercial apenas como fator de desempate/ordenação entre candidatos que já passaram pelo `similarity_threshold` (Q5: Opção A).
  - Aplicar cardinalidade dinâmica: `>= 90%` → `1` tênis; `78%–89%` → `2` tênis; `< 78%` (acima do threshold) → `3` tênis; e fallback controlado (`guardrail_triggered: true`) quando nenhum candidato atingir o rigor mínimo.
- **Rationale**: Garante rastreabilidade completa, resposta determinística de cardinalidade e integridade técnica da porcentagem de aderência exibida ao usuário.
- **Alternatives considered**: Manter chat stateless sem `chat_sessions` — rejeitado porque inviabiliza qualificação multi-turno, feedback por mensagem e auditoria completa (RF10).

## 5. Raio-X Admin no `/chat` e Auditoria de Conversas (RF08, RF10)

- **Decision**:
  - Incluir campo opcional `rag_diagnostics` na resposta de `POST /api/v1/chat/recommendations` **apenas quando `user.role === 'admin'`** (omitido no JSON para usuários comuns), contendo chunks recuperados (`sneaker_id`, `name`, `score`, `excerpt`) e latências (`vector_search_ms`, `llm_generation_ms`, `total_ms`).
  - Criar endpoints admin `GET /api/v1/admin/chat-audits` (suportando os 5 filtros: `positive`, `negative`, `none`, `attention`, `guardrail`) e `GET /api/v1/admin/chat-audits/:sessionId` retornando histórico completo, fluxo RAG, chunks/scores, tokens (`prompt_tokens`, `completion_tokens`) e latência por turno.
- **Rationale**: Protege dados internos contra vazamento para usuários não administradores direto no backend (não apenas ocultando no frontend) e centraliza a observabilidade de custos/qualidade da IA.
- **Alternatives considered**: Expor um endpoint separado de debug após a resposta — rejeitado por duplicar chamadas e risco de dessincronização entre resposta e diagnóstico.
