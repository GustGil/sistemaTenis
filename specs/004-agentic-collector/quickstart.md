# Quickstart & Validation Guide: Collector Agêntico Otimizado (Etapa 3)

**Feature**: `004-agentic-collector` | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/004-agentic-collector/spec.md)

## Pré-requisitos
1. Go `1.25.1+`.
2. Variáveis `.env` para execução real: `MONGOSTRING`, `GEMINI_API_KEY`, `SERPER_API_KEY` (ou `GOOGLE_CSE_API_KEY` + `GOOGLE_CSE_CX`).

## Otimizações Implementadas na Etapa 3
1. **Unificação LLM (`ExtractAndEvaluateSpecs`)**: 1 única chamada Gemini por tênis com JSON Schema unificado (`dimensions`, `technical_specs`, `source_snippets`, `evaluation`), reduzindo 50% do consumo de tokens e RPM.
2. **Amostragem Multi-Query & Ranking de Domínios (`FilterAndRankURLs`)**: Consulta todas as queries pendentes do tênis, bloqueia ruído (`.pdf`, redes sociais, `/search`, `/categoria/`, `/cart`, `/login`), exclui `tried_urls` e ordena por autoridade técnica (Tier 1 reviews laboratoriais > Tier 2 marcas oficiais > Tier 3 PDPs).
3. **Limpeza HTML Priorizada + `source_snippets` + `image_url`**:
   - `PageFetcher.FetchPage` valida `Content-Type: text/html`, prioriza tabelas de especificações técnicas (`table`, `dl`, `[class*="spec"]`, `[class*="ficha"]`) antes de truncar em `maxTextBytes` e descarta todo o HTML bruto.
   - `image_url` (`og:image` / `twitter:image` `https://`) é capturado na Etapa 1 (`scraper/extract.go`) com fallback automático na Etapa 3 (`PageFetcher`).
   - `source_snippets` (`<= 8` evidências curtas com `snippet <= 240` chars) são persistidos no produto e enviados ao Validador da Etapa 4 (`CheckSemanticCohesion`).
4. **Proteção contra Erros Transientes e Cota (`429`)**: Erros `429 RESOURCE_EXHAUSTED`, `5xx`, timeouts e `context.Canceled` acionam `ReleaseCollectionClaim` (devolvendo o tênis para `"generated queries"` sem incrementar `collection_attempts` nem arquivar queries) e pausam o lote com evento SSE `"collector_quota_paused"`.

## Validação Automatizada (Sem Rede Externa)
```powershell
# Testes unitários do Scraper (ImageURL), SearchProvider, URL Filter/Ranker, Fetcher, LLM Schema unificado e Collector Service
go test -count=1 -v ./internal/scraper/... ./internal/search/... ./internal/collector/... ./internal/llm/... ./internal/validator/...

# Compilação completa do repositório
go build ./...
```
