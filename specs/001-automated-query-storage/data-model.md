# Data Model: Armazenamento Automatizado de Queries de Busca

**Feature**: `001-automated-query-storage` | **Date**: 2026-11-28 | **Database**: `SneakerDB` (MongoDB)

## 1. Coleção `shoe` (Tênis — Existente, Preservada)

Mantém compatibilidade total com `models.Tenis` em [internal/models/models.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/models/models.go), sem espelhamento do array de queries.

| Campo (BSON) | Tipo | Obrigatório | Descrição / Regras |
| --- | --- | --- | --- |
| `_id` | `ObjectID` | Sim | Identificador único do tênis |
| `name` | `string` | Sim | Nome do calçado (não pode ser vazio para gerar queries) |
| `price` | `string` | Não | Preço extraído na Etapa 1 |
| `category` | `string` | Não | Categoria esportiva |
| `url` | `string` | Sim | URL canônica do produto |
| `status` | `string` | Sim | Estado no ciclo de vida (`"pending"`, `"generated queries"`, etc.) |
| `prompt` | `string` | Não | Campo legado preservado para retrocompatibilidade |
| `updated_at` | `ISODate` | Não | Timestamp da última atualização de status |

### Transições de Estado Relevantes (`shoe.status`)
- `"pending"` → `"generated queries"`: ocorre somente após validação e persistência bem-sucedida das queries na coleção `search_queries`.
- Qualquer falha de geração ou validação mantém `status` em `"pending"`.

---

## 2. Coleção `search_queries` (Nova)

Cada documento representa uma única consulta de busca gerada pela IA e vinculada explicitamente a um tênis.

| Campo (BSON) | Tipo | Obrigatório | Descrição / Regras |
| --- | --- | --- | --- |
| `_id` | `ObjectID` | Sim | Identificador único da query |
| `sneaker_id` | `ObjectID` | Sim | Referência obrigatória ao `_id` do tênis na coleção `shoe` |
| `query` | `string` | Sim | Texto da consulta após trim de espaços excedentes |
| `normalized_query` | `string` | Sim | Chave canônica normalizada (`strings.ToLower` + espaços colapsados) para deduplicação |
| `status` | `string` | Sim | Estado da query: `"pending_search"`, `"executed"` ou `"archived"` |
| `generation_batch_id` | `string` | Sim | Identificador único do lote/execução que gerou a query (rastreabilidade) |
| `created_at` | `ISODate` | Sim | Data/hora de criação (definida apenas no `$setOnInsert`) |
| `updated_at` | `ISODate` | Sim | Data/hora da última atualização |

### Máquina de Estados (`search_queries.status`)
```text
[geração validada] ──► pending_search ──► executed (consumida pelo Collector na Etapa 3)
                             │
                             ▼ (em regeneração/rollback explícito)
                          archived
```

### Índices Obrigatórios em `search_queries`
1. **Unicidade Idempotente Ativa**:
   - Chaves: `{ sneaker_id: 1, normalized_query: 1 }`
   - Opções: `Unique: true` com `PartialFilterExpression: { status: { $in: ["pending_search", "executed"] } }`
   - Garante zero duplicatas ativas para o mesmo tênis, permitindo manter histórico `archived` caso novas queries sejam geradas após *rollback*.
2. **Consulta por Tênis e Estado**:
   - Chaves: `{ sneaker_id: 1, status: 1 }`
   - Suporta recuperação rápida de todas as queries de um tênis ou apenas as pendentes de busca.

### Plano de Rollback da Migração de Banco (Constituição Princípio VI)
- A criação da coleção `search_queries` e seus índices não altera documentos existentes em `shoe`.
- **Rollback**:
  1. Remover os índices da coleção `search_queries` (`db.search_queries.dropIndexes()`).
  2. Caso necessário reverter completamente antes do uso em produção, remover a coleção (`db.search_queries.drop()`), mantendo a coleção `shoe` intacta.
  3. Para reverter apenas o status de tênis processados por um lote específico, atualizar `{ status: "generated queries" }` vinculados ao `generation_batch_id` de volta para `"pending"`.
