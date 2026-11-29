# Data Model: Chat de Recomendação com IA (RAG)

**Feature**: `008-rag-recommendation-chat` | **Date**: 2026-11-28

## 1. Novos Tipos de Domínio (`internal/models/models.go`)

- **`RecommendationItem`**:
  - `sneaker_id` (`string`): ID hexadecimal do tênis recuperado em `shoe`
  - `justification` (`string`): Justificativa técnica fundamentada nas especificações/ratings e no glossário
- **`RecommendationSynthesis`**:
  - `answer` (`string`): Resposta conversacional consolidada em linguagem natural
  - `recommendations` (`[]RecommendationItem`): Lista ordenada de modelos recomendados

## 2. Impacto no Banco de Dados
- **Nenhuma alteração de schema ou migração necessária**: utiliza os índices `idx_shoe_embedding` (`shoe`) e `idx_glossary_embedding` (`technology_glossary`) já especificados na Etapa 5.
- **Plano de Rollback**: Nenhuma migração aplicada; reversão completa resume-se a remover a rota `/api/v1/chat/recommendations` sem impacto em dados persistidos.
