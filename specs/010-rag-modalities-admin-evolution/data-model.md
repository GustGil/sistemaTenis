# Data Model: 010-rag-modalities-admin-evolution

**Date**: 2026-12-02 | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/010-rag-modalities-admin-evolution/spec.md)

## 1. Coleção `shoe` (Extensão Retrocompatível)

Novos campos adicionados ao struct `models.Tenis` (mantendo todos os campos existentes):

| Campo | Tipo | Descrição / Regras |
|-------|------|--------------------|
| `editorial_description` | `string` | Descrição editorial/técnica da linha e do calçado (RF01). |
| `ideal_for` | `string` | Resumo curto *"Tênis ideal para..."* exibido no comparador e ficha (RF04). |
| `modalities` | `[]string` | Slugs padronizados: `road_running`, `trail_running`, `basketball`, `training_gym`, `tennis_court`, `volleyball`, `casual_daily`. |
| `athletes` | `[]AthleteRef` | Lista estruturada `{ athlete_name, sport_or_category, photo_url }`. |
| `conflict_reason` | `string` | Motivo explícito quando `status == "HUMAN_VERIFICATION"` (RF02). |
| `ratings.stability` | `int` (0–100) | Nota opcional de estabilidade para comparador (RF04). |
| `ratings.energy_return` | `int` (0–100) | Nota opcional de retorno de energia para comparador (RF04). |

### Transições de Estado (RF02)
- `data_extracted` → (`validator` detecta conflito/falta crítica) → `HUMAN_VERIFICATION` (`conflict_reason` preenchido; fora do catálogo público e sem embedding).
- `HUMAN_VERIFICATION` → (Admin **Aprova** no `/admin`) → `data fully collected` → `vectorizing` → `vectorized`.
- `HUMAN_VERIFICATION` → (Admin **Reprova** no `/admin`) → limpa extração atual, `conflict_reason: ""` e retorna para `generated queries` (ou `pending`) na fila de coleta.

### Índices Adicionais em `shoe`
- `{ modalities: 1, status: 1 }` (`idx_shoe_modalities_status`) para filtragem rápida por modalidade e contagem.
- Índice vetorial `idx_shoe_embedding` no Atlas: adicionar campo `{ "type": "filter", "path": "modalities" }` para pré-filtragem no `$vectorSearch`.

---

## 2. Coleção `system_settings` (Novo Documento Único `runtime_guardrails`)

| Campo | Tipo | Default | Descrição |
|-------|------|---------|-----------|
| `_id` | `string` | `"runtime_guardrails"` | Chave fixa singleton lida a cada requisição RAG. |
| `similarity_threshold` | `float64` | `0.70` | Rigor mínimo de similaridade (`0.30` a `0.95`) aplicado no `/chat`. |
| `commercial_priorities` | `[]BrandPriorityRule` | `[]` | Regras `{ brand: string, boost_weight: float64, active: bool }` aplicadas apenas no desempate/re-ranking. |
| `updated_by` | `string` | — | E-mail/ID do administrador que salvou a última alteração. |
| `updated_at` | `time.Time` | — | Timestamp UTC da última atualização. |

---

## 3. Coleções `chat_sessions` & `chat_turns` (Auditoria, Multi-turno e Feedback)

### `chat_sessions`
| Campo | Tipo | Descrição |
|-------|------|-----------|
| `_id` | `ObjectID` | Identificador da sessão. |
| `user_id` | `ObjectID` | Usuário autenticado dono da sessão. |
| `user_email` | `string` | E-mail para exibição rápida na auditoria admin. |
| `qualification_used` | `bool` | Indica se a rodada única de qualificação já foi feita nesta sessão. |
| `last_feedback` | `string` | Resumo do último feedback (`"useful"`, `"not_useful"`, `""`). |
| `has_guardrail_trigger` | `bool` | Flag para filtro rápido *Guardrail Acionado*. |
| `requires_attention` | `bool` | Flag calculada (baixa aderência `< 70%` ou latência `total_ms > 5000`). |
| `created_at` / `updated_at` | `time.Time` | Timestamps UTC. |

### `chat_turns`
| Campo | Tipo | Descrição |
|-------|------|-----------|
| `_id` | `ObjectID` | Identificador do turno (usado no feedback). |
| `session_id` | `ObjectID` | Referência para `chat_sessions`. |
| `user_message` | `string` | Pergunta original do usuário. |
| `rewritten_query` | `string` | Query expandida com histórico recente. |
| `extracted_filters` | `map[string]any` | Metadados extraídos (`modality`, `brand`, `max_price_cents`, `drop`, `weight`). |
| `is_qualification` | `bool` | `true` se o turno retornou perguntas de qualificação. |
| `assistant_answer` | `string` | Texto da resposta enviada. |
| `recommendations` | `[]TurnRecommendation` | `{ sneaker_id, name, adherence_pct, justification, sources }`. |
| `retrieved_chunks` | `[]RetrievedChunk` | `{ sneaker_id, sneaker_name, similarity_score, excerpt }`. |
| `guardrail_triggered` | `bool` | `true` se nenhum modelo atingiu `similarity_threshold`. |
| `latency_ms` | `{ vector_search_ms, llm_generation_ms, total_ms }` | Breakdown de latência em milissegundos. |
| `tokens` | `{ input_tokens, output_tokens, total_tokens }` | Consumo de tokens do turno. |
| `feedback` | `string` | `""`, `"useful"` ou `"not_useful"`. |
| `feedback_at` | `*time.Time` | Timestamp do voto. |
| `created_at` | `time.Time` | Timestamp UTC. |
