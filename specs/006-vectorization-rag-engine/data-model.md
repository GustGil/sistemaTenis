# Data Model: Vetorização e Indexação Vetorial (Etapa 5)

**Feature**: `006-vectorization-rag-engine` | **Date**: 2026-11-28 | **Database**: `SneakerDB` (MongoDB)

## 1. Evolução da Coleção `shoe` (Retrocompatível)

| Campo (BSON) | Tipo | Obrigatório | Descrição / Regras |
| --- | --- | --- | --- |
| `embedding` | `[]float32` | Não | Vetor semântico com exatamente `768` dimensões finitas |
| `updated_at` | `ISODate` | Não | Timestamp da última atualização/vetorização concluída |
| `vectorization_attempts` | `int` | Não | Contador de tentativas de vetorização na Etapa 5 (padrão máximo: `3`) |
| `last_vectorization_error` | `string` | Não | Motivo da última falha de vetorização |
| `vectorization_started_at` | `ISODate` | Não | Timestamp da reivindicação atômica (`"vectorizing"`) |

### Novas Constantes de Status (`shoe.status`)
- `"vectorizing"`: reivindicado atomicamente por um worker da Etapa 5.
- `"vectorized"`: vetor de `768` dimensões persistido e pronto para `$vectorSearch` / RAG.
- `"vectorization_failed"`: excedeu `MaxRetries` (padrão `3`) sem sucesso na vetorização.

## 2. Nova Coleção `technology_glossary`

| Campo (BSON) | Tipo | Obrigatório | Descrição / Regras |
| --- | --- | --- | --- |
| `_id` | `ObjectID` | Sim | Identificador único MongoDB |
| `key` | `string` | Sim | Chave canônica única (índice único `uniq_glossary_key`) |
| `name` | `string` | Sim | Nome da tecnologia ou atributo técnico |
| `domain` | `string` | Sim | Domínio (`materials`, `cushioning`, `grip`, `comfort`, `weight`, `durability`) |
| `description` | `string` | Sim | Descrição técnica padronizada usada na vetorização |
| `content_hash` | `string` | Sim | Hash SHA-256 do conteúdo canônico para *skip* idempotente |
| `embedding` | `[]float32` | Sim | Vetor semântico com exatamente `768` dimensões finitas |
| `updated_at` | `ISODate` | Sim | Timestamp da última sincronização |

### Índices Documentais e Vetoriais
- **Documentais (`technology_glossary`)**: `uniq_glossary_key` (`{ key: 1 }`, `Unique: true`) e `idx_glossary_domain` (`{ domain: 1 }`).
- **Atlas Vector Search (`shoe`)**: `idx_shoe_embedding` — tipo `vectorSearch`, campo `embedding`, `numDimensions: 768`, `similarity: "cosine"`, filtros `status`, `category`, `brand`, `price_cents`.
- **Atlas Vector Search (`technology_glossary`)**: `idx_glossary_embedding` — tipo `vectorSearch`, campo `embedding`, `numDimensions: 768`, `similarity: "cosine"`, filtro `domain`.

### Plano de Rollback da Migração (Constituição Princípio VI)
- Campos em `shoe` são estritamente aditivos (`omitempty`); documentos legados permanecem compatíveis.
- **Rollback**: `UpdateMany` em `shoe` revertendo `"vectorizing"` / `"vectorization_failed"` / `"vectorized"` para `"data fully collected"` (e `$unset` opcional de `embedding`), e remoção opcional da coleção/índices de `technology_glossary` sem afetar as Etapas 1–4.
