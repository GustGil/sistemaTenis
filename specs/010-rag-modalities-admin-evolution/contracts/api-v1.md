# API Contracts: 010-rag-modalities-admin-evolution

Base path: `/api/v1` (compatibilidade retroativa preservada).

---

## 1. Catálogo, Modalidades & Comparação (Público)

### `GET /api/v1/sneakers`
Query params adicionais:
- `modality` (opcional): slug da modalidade (`road_running`, `trail_running`, `basketball`, `training_gym`, `tennis_court`, `volleyball`, `casual_daily`).
- `search` (opcional): busca textual por nome/marca/descrição.
- Mantém `category`, `brand`, `min_price_cents`, `max_price_cents`, `min_cushioning`, `min_grip`, `min_comfort`, `min_weight`, `min_durability`, `page`, `limit`.

### `GET /api/v1/sneakers/modalities`
Retorna as modalidades padronizadas com contagem de tênis validados (`vectorized`):
```json
{
  "data": {
    "modalities": [
      { "slug": "road_running", "label": "Corrida de Rua", "count": 12 },
      { "slug": "trail_running", "label": "Trail Running", "count": 4 }
    ]
  }
}
```

### `POST /api/v1/sneakers/compare`
Estende a resposta atual (`sneakers`, `winners`) com:
- `overall_winner_id`: ID do modelo com maior pontuação geral.
- `attribute_winners`: mapa por atributo (`cushioning`, `grip`, `comfort`, `weight`, `durability`, `stability`, `energy_return`, `price_cents`, `drop_mm`).
- `suggested_pairs`: lista de até 3 pares concorrentes sugeridos da mesma modalidade/categoria.

---

## 2. Chat Recomendador, Sessões, Feedback & Raio-X Admin (Autenticado)

### `POST /api/v1/chat/recommendations`
Request:
```json
{
  "session_id": "opcional-objectid",
  "message": "Quero um tênis leve para corrida de rua",
  "skip_qualification": false,
  "category": "",
  "brand": "",
  "max_price_cents": 120000
}
```
Response:
```json
{
  "data": {
    "session_id": "...",
    "turn_id": "...",
    "is_qualification": false,
    "qualification_questions": [],
    "answer": "...",
    "recommendations": [
      {
        "sneaker": { "...": "..." },
        "adherence_pct": 92,
        "justification": "...",
        "sources": [{ "title": "RunRepeat", "url": "https://..." }]
      }
    ],
    "glossary_technologies": [],
    "rag_diagnostics": {
      "rewritten_query": "...",
      "similarity_threshold": 0.70,
      "chunks": [{ "sneaker_id": "...", "sneaker_name": "...", "score": 0.89, "excerpt": "..." }],
      "latency": { "vector_search_ms": 42, "llm_generation_ms": 610, "total_ms": 670 }
    }
  }
}
```
> **Regra de segurança**: `rag_diagnostics` é incluído **exclusivamente** quando `user.role == "admin"`, sendo omitido (`omitempty` + `nil`) para usuários comuns.

### `POST /api/v1/chat/turns/:turnId/feedback`
Request: `{ "feedback": "useful" | "not_useful" }`
Response: `{ "data": { "turn_id": "...", "feedback": "useful" } }`

---

## 3. Verificação Humana, Guardrails & Auditoria (Admin Only)

### `GET /api/v1/pipeline/human-verification`
Lista tênis com `status == "HUMAN_VERIFICATION"` (campos extraídos, `conflict_reason`, fontes).

### `POST /api/v1/pipeline/human-verification/:id/approve`
Body opcional com correções manuais (`name`, `brand`, `editorial_description`, `ideal_for`, `modalities`, `athletes`, `ratings`, `price_cents`). Atualiza o registro, limpa `conflict_reason`, move para `data fully collected` e dispara vetorização.

### `POST /api/v1/pipeline/human-verification/:id/reject`
Descarta extração atual (`conflict_reason` limpo, `extracted_specs` zerado) e recoloca o tênis em `generated queries` (ou `pending`) para nova coleta do zero.

### `GET /api/v1/admin/settings` & `PUT /api/v1/admin/settings`
Lê e atualiza `system_settings` (`similarity_threshold` entre `0.30` e `0.95`, e `commercial_priorities`: `[{ "brand": "Asics", "boost_weight": 0.05, "active": true }]`).

### `GET /api/v1/admin/chat-audits`
Query param `filter`: `all` | `positive` | `negative` | `none` | `attention` | `guardrail`.
Retorna lista paginada de sessões com metadados de feedback, tokens totais, latência média e flags.

### `GET /api/v1/admin/chat-audits/:sessionId`
Retorna sessão completa com todos os turnos (`user_message`, `rewritten_query`, `extracted_filters`, `assistant_answer`, `recommendations`, `retrieved_chunks`, `tokens`, `latency_ms`, `guardrail_triggered`, `feedback`).
