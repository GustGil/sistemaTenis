# Data Model: API Backend REST, Autenticação e Controle do Pipeline

**Feature**: `003-backend-rest-api` | **Date**: 2026-11-28 | **Database**: `SneakerDB` (MongoDB)

## 1. Coleção `users` (Nova)

| Campo (BSON) | Tipo | Obrigatório | Descrição / Regras |
| --- | --- | --- | --- |
| `_id` | `ObjectID` | Sim | Identificador único do usuário |
| `name` | `string` | Sim | Nome completo (`min 2`, `max 100`) |
| `email` | `string` | Sim | E-mail normalizado (`strings.ToLower` + trim); chave única |
| `password_hash` | `string` | Sim | Hash bcrypt (nunca serializado em respostas JSON: `json:"-"`) |
| `role` | `string` | Sim | `"user"` ou `"admin"` (padrão `"user"`) |
| `created_at` | `ISODate` | Sim | Data de criação |
| `updated_at` | `ISODate` | Sim | Data da última atualização |

- **Índice obrigatório**: `{ email: 1 }` (`Unique: true`, `Name: "uniq_user_email"`).

## 2. Coleção `shoe` (Evolução Retrocompatível)

Mantém todos os campos das Features `001` e `002`, adicionando campos opcionais estruturados para filtros e comparação:

| Campo (BSON) | Tipo | Obrigatório | Descrição / Regras |
| --- | --- | --- | --- |
| `brand` | `string` | Não | Marca do calçado (ex.: `"Nike"`) |
| `price_cents` | `int64` | Não | Preço inteiro em centavos para filtros exatos de faixa |
| `ratings` | `Ratings` | Não | Inteiros `0–100`: `cushioning`, `grip`, `comfort`, `weight`, `durability` |

- **Índices adicionais**: `{ category: 1, brand: 1, price_cents: 1 }` (`idx_shoe_catalog_filter`).

## 3. Coleção `care_guides` (Nova)

| Campo (BSON) | Tipo | Obrigatório | Descrição / Regras |
| --- | --- | --- | --- |
| `_id` | `ObjectID` | Sim | Identificador único |
| `material` | `string` | Sim | Tipo de material normalizado (ex.: `"knit"`, `"leather"`, `"mesh"`, `"suede"`) |
| `title` | `string` | Sim | Título do guia |
| `instructions` | `[]string` | Sim | Passo a passo de lavagem e conservação |
| `warnings` | `[]string` | Não | Cuidados a evitar |
| `video_urls` | `[]string` | Não | Links curados de referência |
| `updated_at` | `ISODate` | Sim | Última atualização |

- **Índice obrigatório**: `{ material: 1 }` (`Unique: true`, `Name: "uniq_care_material"`).

## Plano de Rollback da Migração de Banco (Constituição Princípio VI)
- A adição de `brand`, `price_cents` e `ratings` em `shoe` é estritamente aditiva e opcional; documentos legados permanecem válidos.
- **Rollback**:
  1. Remover índice `idx_shoe_catalog_filter` em `shoe`.
  2. Remover coleções `users` e `care_guides` (ou apenas seus índices) se necessário reverter antes da entrada em produção.
