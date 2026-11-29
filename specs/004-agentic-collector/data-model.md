# Data Model: Otimização do Collector Agêntico e Extração Estruturada (Etapa 3)

**Feature**: `004-agentic-collector` | **Date**: 2026-11-29 | **Database**: `SneakerDB` (MongoDB)

## 1. Evolução da Coleção `shoe` (Aditiva e Retrocompatível)

Todos os campos novos utilizam `omitempty`, preservando 100% de compatibilidade com documentos existentes e contratos REST:

| Campo (BSON) | Tipo | Obrigatório | Descrição / Regras |
| --- | --- | --- | --- |
| `image_url` | `string` | Não | URL da imagem demonstrativa do tênis (`og:image` / `twitter:image`) capturada na Etapa 1 ou fallback da Etapa 3 |
| `dimensions` | `Dimensions` | Não | `length_mm`, `width_mm`, `height_mm`, `foam_height_mm` (`float64`) |
| `technical_specs` | `TechnicalSpecs` | Não | `cushioning_technology`, `outsole_pattern`, `materials_by_part` (`upper`, `midsole`, `outsole`, `lining`) |
| `source_snippets` | `[]SourceEvidence` | Não | Até 8 evidências curtas (`field`, `source_url`, `snippet` `<= 240` chars) comprovando os dados extraídos sem armazenar HTML bruto |
| `tried_urls` | `[]string` | Não | Lista de URLs já processadas em tentativas anteriores da Etapa 3 para garantir rotação de fontes em retries |
| `collection_attempts` | `int` | Não | Contador de tentativas de qualidade da Etapa 3 (incrementado apenas em falha de conteúdo, nunca em `429`/`context.Canceled`) |
| `last_collection_error` | `string` | Não | Motivo da última reprovação ou erro para diagnóstico |
| `collection_started_at` | `ISODate` | Não | Timestamp da reivindicação atômica (`"collecting"`) |

### Subdocumento `SourceEvidence` (`source_snippets`)

```go
type SourceEvidence struct {
	Field     string `bson:"field" json:"field"`           // Ex.: "midsole", "foam_height_mm", "cushioning_technology"
	SourceURL string `bson:"source_url" json:"source_url"` // URL canônica de onde o dado foi extraído
	Snippet   string `bson:"snippet" json:"snippet"`       // Trecho textual curto (máx. 240 caracteres)
}
```

### Máquina de Estados Refinada (Etapa 3)

```text
"generated queries" ──(ClaimNextForCollection: atômico)──► "collecting"
        ▲                                                       │
        ├──(Erro Transiente: 429 / 5xx / Canceled)──────────────┤ (ReleaseCollectionClaim: attempts inalterado)
        │                                                       │
        ├──(Reprovação Qualidade & attempts < MaxRetries)───────┤ (RollbackCollection: attempts++, salva tried_urls)
        │                                                       │
        │                         ┌──(Avaliador: approved)──────┼──(attempts >= MaxRetries)──► "collection_failed" (+ queries archived)
        │                         ▼                             
        │                  "data_extracted" (+ dimensions, technical_specs, source_snippets, image_url, queries executed)
```

## 2. Plano de Rollback da Migração (Constituição Princípio VI)
- Todos os campos (`image_url`, `source_snippets`, `tried_urls`) são opcionais (`omitempty`).
- **Rollback**: Reverter documentos em `"collecting"` ou `"collection_failed"` para `"generated queries"` e remover campos opcionais via `$unset: { source_snippets: "", tried_urls: "" }` caso necessário, sem perda de dados das Etapas 1 e 2.
