# Implementation Plan: Otimização de Eficiência e Confiabilidade do Collector Agêntico (Etapa 3)

**Branch**: `004-agentic-collector` | **Date**: 2026-11-29 | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/004-agentic-collector/spec.md)

**Input**: Code Review em 2 Eixos (`mattpocock/skills/engineering/code-review` — *Standards Axis* & *Spec Axis*) + Plano de Eficiência da Etapa 3 (`internal/collector`, `internal/llm`, `internal/product`, `internal/scraper`).

## Summary

Elevar a eficiência, precisão e resiliência do Collector da Etapa 3 eliminando gargalos de tokens/latência e loops de retentativa estéreis identificados no code review:
1. **Unificação LLM (`ExtractAndEvaluateSpecs`)**: Fundir `ExtractTechnicalSpecs` e `EvaluateExtraction` em uma única chamada Gemini com *Structured Outputs* (JSON Schema estrito), reduzindo em ~50% o consumo de tokens, latência de LLM e pressão sobre o rate-limit (RPM).
2. **Amostragem Balanceada de Queries + Filtro/Ranking de Domínios**: Coletar candidatos de **todas** as queries pendentes do tênis (com concorrência controlada), descartar URLs de ruído (listagens, redes sociais, PDFs, carrinho/login) e ordenar por autoridade técnica (reviews laboratoriais > domínio oficial da marca > varejo especializado) antes do download HTTP.
3. **Extração HTML Focada + Captura Oportunista de `image_url` e `source_snippets`**: Validar `Content-Type: text/html`, priorizar blocos `<main>`/`<article>`/tabelas técnicas antes do truncamento em `maxTextBytes`, extrair `og:image`/`twitter:image` (no Scraper da Etapa 1 e como fallback no `PageFetcher` da Etapa 3) e persistir `source_snippets` (`[]models.SourceEvidence` curtos + URL da fonte, zero HTML bruto) para embasar a Etapa 4 (Validador).
4. **Separação entre Erro Transiente e Rollback de Qualidade + Rotação de Tentativas**: Impedir que erros `429`/`5xx`/`context.Canceled` incrementem `collection_attempts` ou arquivem queries; em reprovações reais de qualidade, rotacionar URLs/queries já tentadas sem regredir desnecessariamente para a Etapa 2.

## Technical Context

**Language/Version**: Go `1.25.1` (módulo `sistemaTenis`)  
**Primary Dependencies**: `github.com/PuerkitoBio/goquery`, `google.golang.org/genai`, `go.mongodb.org/mongo-driver/v2`, `net/http`  
**Storage**: MongoDB (`SneakerDB`), coleções `shoe` e `search_queries`  
**Testing**: `go test -race` com `httptest` / `http.RoundTripper` in-memory para `SearchProvider` e `PageFetcher`, além de testes unitários de ranking de URLs, unificação LLM, preservação de `source_snippets`, captura de `image_url` e distinção erro transiente vs. rollback  
**Target Platform**: Worker/CLI (`cmd/collector`) e `pipeline.Controller` (`cmd/api`)  
**Performance Goals**:
- Redução de **50% nas chamadas LLM da Etapa 3** (de 2 para 1 chamada por tênis processado).
- Cobertura de **100% das queries geradas por tênis** via amostragem round-robin ranqueada por domínio antes do corte em `MaxSourcesPerShoe`.
- **0 rollbacks destrutivos** causados por rate-limit (`429`) ou cancelamento de contexto.
**Constraints**: Zero HTML/texto bruto persistido no MongoDB (Constituição Princípio IV); `source_snippets` limitado a citações curtas (`<= 240` chars por evidência); *Structured Outputs* obrigatórios (Princípio II); retrocompatibilidade integral de interfaces e documentos BSON (Princípio VI).

## Constitution Check

- **I. Qualidade de Código, Entrega Sólida e Concisa**: **PASS** — Funções coesas de filtro/ranking de URL (`url_ranker.go`), extração focada em conteúdo técnico e tratamento explícito de erros transientes vs. domínio.
- **II. Idempotência e Confiabilidade de Pipeline**: **PASS** — Chamada única `ExtractAndEvaluateSpecs` via JSON Schema estrito; erros transientes (`429`/`5xx`/`context.Canceled`) liberam o claim para `"generated queries"` sem incrementar `collection_attempts`.
- **III. Desacoplamento de Provedores**: **PASS** — Mantém `SearchProvider` e `CollectorLLM` desacoplados de implementações concretas.
- **IV. Precisão de Dados, Privacidade e Armazenamento Enxuto**: **PASS** — HTML e texto limpo de até 72 KB continuam 100% descartados em memória; apenas `source_snippets` estruturados curtos (URL + campo + trecho `<= 240` caracteres) e `image_url` são persistidos.
- **V. Observabilidade em Tempo Real**: **PASS** — Eventos SSE estruturados diferenciam `collector_transient_retry` / `collector_quota_paused` de `collector_rollback`.
- **VI. Compatibilidade de APIs, Limites de Serviços e Migrações**: **PASS** — Campos `image_url`, `source_snippets` e `tried_urls` são opcionais (`omitempty`), mantendo retrocompatibilidade total.

## Project Structure

### Documentation (this feature)

```text
specs/004-agentic-collector/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
└── contracts/
    └── stage3-contracts.md
```

### Source Code (repository root)

```text
internal/
├── models/
│   └── models.go                    # Adiciona ImageURL, SourceEvidence (source_snippets), ExtractionEvaluationResult e TriedURLs
├── scraper/
│   ├── extract.go                   # Extrai ImageURL (og:image / twitter:image / img principal) na Etapa 1
│   └── extract_test.go              # Testes de extração de imagem no scraper inicial
├── llm/
│   ├── provider.go                  # Adiciona ExtractAndEvaluateSpecs na interface CollectorLLM (mantendo métodos legados depreciados ou adaptados)
│   ├── gemini.go                    # Implementa ExtractAndEvaluateSpecs em 1 única chamada JSON Schema (specs + evaluation + source_snippets)
│   └── gemini_test.go               # Testes de contrato JSON Schema unificado
├── product/
│   └── storage.go                   # Atualiza SaveExtractedSpecs (salva image_url e source_snippets), ReleaseCollectionClaim (erro transiente) e RollbackCollection (registra tried_urls)
└── collector/
    ├── url_filter.go                # Filtro de ruído (PDF, social, listagens, login/cart) e score de autoridade de domínio + seleção round-robin entre queries
    ├── url_filter_test.go           # Testes de priorização e bloqueio de URLs
    ├── fetcher.go                   # Validação Content-Type, extração priorizada (<main>/<article>/<table>) + fallback de og:image (FetchResult)
    ├── fetcher_test.go              # Testes de limpeza focada, rejeição de binários/PDF e extração de og:image
    ├── service.go                   # Busca concorrente por query, seleção ranqueada, chamada única ExtractAndEvaluateSpecs, proteção contra 429/transient errors
    └── service_test.go              # Testes concorrentes (-race) cobrindo chamada única LLM, rotação de URLs em retry e erro transiente sem perda de tentativas
```

## Fases de Implementação Concisas

### Fase 1: Unificação LLM (`ExtractAndEvaluateSpecs`) & Resiliência a Erros Transientes
1. **Unificar Schema no `GeminiProvider` ([internal/llm/gemini.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/llm/gemini.go))**:
   - Criar `ExtractAndEvaluateSpecs(ctx, sneaker, sources []SourceDocument) (*models.ExtractionEvaluationResult, error)` com um único JSON Schema que retorna simultaneamente:
     - `dimensions` (`length_mm`, `width_mm`, `height_mm`, `foam_height_mm`)
     - `technical_specs` (`cushioning_technology`, `outsole_pattern`, `materials_by_part`)
     - `source_snippets` (`[]models.SourceEvidence`: `field`, `url`, `snippet` máx. 240 chars)
     - `evaluation` (`approved`, `reason`, `missing_fields`)
   - Elimina o reenvio de até 72 KB de texto limpo por tênis.
2. **Blindar Rollback contra Falhas de Infraestrutura ([internal/collector/service.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/collector/service.go) & [internal/product/storage.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/product/storage.go))**:
   - Adicionar `ReleaseCollectionClaim(ctx, sneakerID, reason)`: quando ocorrer erro transiente (`429`, `5xx`, timeout de rede na busca/LLM ou `context.Canceled`), reverter status de `"collecting"` para `"generated queries"` **sem** incrementar `collection_attempts` e **sem** arquivar queries.
   - Detectar esgotamento de cota diária (`isQuotaExhaustedError`) para pausar o lote com evento SSE claro em vez de falhar os tênis em cascata.

### Fase 2: Seleção Inteligente de Fontes, Amostragem de Queries e Rotação em Retries
1. **Executar Todas as Queries Pendentes com Amostragem Diversificada ([internal/collector/service.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/collector/service.go))**:
   - Remover o `break` prematuro no loop de queries que ignorava as queries 3–5 assim que as 2 primeiras retornavam 6 links.
   - Executar todas as queries pendentes do tênis (com semáforo de busca configurável, ex.: 2–3 buscas concorrentes), coletar todos os `SearchResult` candidatos e só então ranquear e selecionar o top `MaxSourcesPerShoe` (6).
2. **Filtro e Score de Domínios pré-Download ([internal/collector/url_filter.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/collector/url_filter.go))**:
   - **Descartar antes do HTTP**: extensões não-HTML (`.pdf`, `.jpg`, `.png`, `.zip`, `.mp4`), redes sociais/vídeo (`youtube.com`, `instagram.com`, `tiktok.com`, `pinterest.com`, `facebook.com`, `reddit.com`), e rotas de listagem/busca/carrinho (`/search`, `/busca`, `/categoria/`, `/category/`, `/collection/`, `/cart`, `/login`).
   - **Ordenar por Tier de Autoridade**:
     - *Tier 1 (Score +100)*: Reviews técnicos e laboratoriais (`runrepeat.com`, `solereview.com`, `doctors-of-running`, `believeintherun.com`, `roadtrailrun.com`, `weartesters.com`).
     - *Tier 2 (Score +70)*: Sites oficiais das marcas (`nike.com`, `adidas.com`, `asics.com`, `newbalance.com`, `puma.com`, `saucony.com`, `hoka.com`, `mizuno.com`, `olympikus.com.br`, `fila.com.br`).
     - *Tier 3 (Score +40)*: Páginas de produto específico em varejistas esportivos (URL do próprio produto `sneaker.Url` ou PDPs com match de tokens do modelo no path/título).
     - *Bonus (+20)*: Presença de tokens-chave do nome do modelo no `Title`/`Snippet` do resultado da busca.
3. **Rotação Real em Caso de Rollback de Qualidade**:
   - Registrar as URLs já baixadas em `tried_urls` no documento do tênis durante o rollback. Na tentativa seguinte (`collection_attempts < MaxRetries`), o filtro exclui `tried_urls`, forçando o Collector a baixar o próximo conjunto de URLs ranqueadas das queries existentes (sem voltar à Etapa 2 e sem repetir os mesmos 6 links!).

### Fase 3: Limpeza HTML Direcionada, `source_snippets` e Captura de `image_url`
1. **Upgrade no `PageFetcher` ([internal/collector/fetcher.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/collector/fetcher.go))**:
   - Retornar `FetchedPage { URL, Title, CleanText, ImageURL }`.
   - Validar `Content-Type` (`text/html` ou `application/xhtml+xml`) antes do parse.
   - Remover ruído estrutural adicional (`aside`, `form`, `iframe`, `[role="navigation"]`, `[aria-hidden="true"]`, `.cookie`, `.newsletter`, `.related-products`).
   - Priorizar a extração de tabelas/listas técnicas (`table`, `dl`, `[class*="spec"]`, `[class*="ficha"]`, `[class*="detail"]`) concatenadas com o texto de `main, article` antes de aplicar o limite `maxTextBytes` (`12.000` bytes), evitando que o cabeçalho da página corte a ficha técnica.
2. **Captura Oportunista de `image_url` ([internal/scraper/extract.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/scraper/extract.go) & [internal/collector/fetcher.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/collector/fetcher.go))**:
   - No `scraper/extract.go` (Etapa 1): extrair `meta[property="og:image"]`, `meta[name="twitter:image"]` ou imagem principal do produto e persistir em `Tenis.ImageURL`.
   - No `collector/fetcher.go` (Etapa 3): se `sneaker.ImageURL == ""` ao iniciar a coleta, capturar `og:image` da fonte de maior autoridade que pertença ao domínio da marca/loja do produto.
3. **Persistência de `source_snippets` para a Etapa 4 ([internal/models/models.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/models/models.go) & [internal/product/storage.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/product/storage.go))**:
   - Persistir `source_snippets` (`[]models.SourceEvidence`, limitado a até 8 trechos curtos de `<= 240` caracteres com `field`, `value`, `snippet`, `source_url`) junto com `dimensions` e `technical_specs`.
   - O Validador (Etapa 4) passa a receber essas evidências factuais para auditar a coesão sem alucinar.

## Complexity Tracking

Nenhuma violação à Constituição identificada. Todas as mudanças reduzem chamadas externas, mantêm zero HTML bruto no banco e preservam as interfaces existentes.
