# Data Model: Coleta Básica Idempotente (Crawler, Scraper e Persistência)

**Feature**: `002-idempotent-crawler-scraper` | **Date**: 2026-11-28 | **Database**: `SneakerDB` (MongoDB)

## 1. Coleção `shoe` (Produtos — Evolução Compatível)

Preserva os campos BSON existentes em `models.Tenis` ([internal/models/models.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/models/models.go)), adicionando `created_at` opcional e índice único na chave natural `url`.

| Campo (BSON) | Tipo | Obrigatório | Descrição / Regras |
| --- | --- | --- | --- |
| `_id` | `ObjectID` | Sim | Identificador único do produto |
| `url` | `string` | Sim | URL canônica normalizada (chave natural única) |
| `name` | `string` | Sim | Nome extraído do produto (não pode ser vazio na persistência) |
| `category` | `string` | Não | Categoria esportiva normalizada (`data.CleanCategory`) |
| `price` | `string` | Não | Preço extraído da página de origem |
| `status` | `string` | Sim | Definido como `"pending"` apenas no `$setOnInsert` (não regride em *upserts*) |
| `prompt` | `string` | Não | Campo legado preservado |
| `created_at` | `ISODate` | Não | Data/hora de criação (definida apenas no `$setOnInsert`) |
| `updated_at` | `ISODate` | Não | Data/hora da última atualização |

### Política de Armazenamento Enxuto (Constituição Princípio IV)
- Nenhum payload HTML ou texto bruto da página é armazenado em `shoe` ou em qualquer outra coleção.

### Índices Obrigatórios em `shoe`
1. **Unicidade por URL Canônica**:
   - Chaves: `{ url: 1 }`
   - Opções: `Unique: true`, `Name: "uniq_shoe_url"`
   - Impede inserção de produtos duplicados mesmo sob execuções concorrentes.
2. **Consulta por Status (Etapa 2)**:
   - Chaves: `{ status: 1 }`
   - Opções: `Name: "idx_shoe_status"`
   - Otimiza `FindPendingSneakers` da Etapa 2.

### Plano de Rollback da Migração de Banco (Constituição Princípio VI)
- Caso já existam documentos duplicados por `url` em ambiente pré-existente antes da criação do índice `uniq_shoe_url`, um script/pré-checagem deve deduplicar mantendo o documento mais recente antes de aplicar o índice único.
- **Rollback**:
  1. Remover os índices adicionados (`db.shoe.dropIndex("uniq_shoe_url")`, `db.shoe.dropIndex("idx_shoe_status")`).
  2. Os documentos existentes em `shoe` permanecem íntegros e compatíveis com os consumidores anteriores (`created_at` e `updated_at` são opcionais).
