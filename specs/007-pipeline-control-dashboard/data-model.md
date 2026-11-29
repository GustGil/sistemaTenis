# Data Model: Dashboard de Controle e Tabelas por Estado do Pipeline

**Feature**: `007-pipeline-control-dashboard` | **Date**: 2026-11-28 | **Database**: `SneakerDB` (MongoDB)

## 1. Evolução Aditiva da Coleção `shoe`

| Campo (BSON) | Tipo | Obrigatório | Descrição / Regras |
| --- | --- | --- | --- |
| `paused` | `bool` | Não | Quando `true`, impede reivindicação do tênis por workers das Etapas 2–5 |
| `paused_reason` | `string` | Não | Motivo opcional informado ao pausar o tênis |
| `paused_at` | `ISODate` | Não | Timestamp da pausa individual |

### Impacto nas Consultas de Reivindicação (Etapas 2–5)
- Todas as queries de reivindicação (`ClaimNextForCollection`, `ClaimNextForValidation`, `ClaimNextForVectorization` e busca de `pending` na Etapa 2) adicionam o predicado `paused: { $ne: true }`.
- Documentos existentes sem o campo `paused` continuam elegíveis normalmente.

### Plano de Rollback da Migração (Constituição Princípio VI)
- Campos estritamente aditivos (`omitempty`); nenhum índice novo obrigatório além do índice existente `idx_shoe_status`.
- **Rollback**: `UpdateMany` removendo `paused`, `paused_reason` e `paused_at` (`$unset`) restaura o estado anterior sem perda de dados.
