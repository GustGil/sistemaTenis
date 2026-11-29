# Data Model: Validação de Estrutura, Coesão e Motor de Rating (Etapa 4)

**Feature**: `005-validation-rating-engine` | **Date**: 2026-11-28 | **Database**: `SneakerDB` (MongoDB)

## 1. Evolução da Coleção `shoe` (Retrocompatível)

| Campo (BSON) | Tipo | Obrigatório | Descrição / Regras |
| --- | --- | --- | --- |
| `ratings` | `Ratings` | Não | Inteiros `0–100`: `cushioning`, `grip`, `comfort`, `weight`, `durability` |
| `validation_attempts` | `int` | Não | Contador de tentativas/rollbacks da Etapa 4 (padrão máximo: `3`) |
| `last_validation_error` | `string` | Não | Motivo da última reprovação na Etapa 4 |
| `validation_started_at` | `ISODate` | Não | Timestamp da reivindicação atômica (`"validating"`) |

### Novas Constantes de Status (`shoe.status`)
- `"validating"`: reivindicado atomicamente por um worker da Etapa 4.
- `"data fully collected"`: validado e pontuado (`0–100`), pronto para Etapa 5 (Vetorização).
- `"validation_failed"`: excedeu `MaxRetries` (padrão `3`) sem aprovação.

### Plano de Rollback da Migração (Constituição Princípio VI)
- Campos estritamente aditivos (`omitempty`); documentos legados permanecem compatíveis.
- **Rollback**: `UpdateMany` revertendo `"validating"` / `"validation_failed"` para `"data_extracted"` se necessário.
