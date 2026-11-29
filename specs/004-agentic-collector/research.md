# Research: Otimização de Eficiência e Confiabilidade do Collector Agêntico (Etapa 3)

**Feature**: `004-agentic-collector` | **Date**: 2026-11-29

## 1. Unificação de Extração + Autoavaliação em 1 Chamada LLM (`ExtractAndEvaluateSpecs`)

- **Decision**: Unificar `ExtractTechnicalSpecs` e `EvaluateExtraction` em uma única chamada Gemini (`ExtractAndEvaluateSpecs`) utilizando *Structured Outputs* (`ResponseMIMEType: "application/json"` + `ResponseSchema` combinando `dimensions`, `technical_specs`, `source_snippets` e `evaluation`).
- **Rationale**:
  - Na implementação anterior (`internal/collector/service.go:224-242`), o Collector enviava `cleanTexts` (até `6 × 12 KB = 72 KB`) duas vezes seguidas para o mesmo modelo Gemini (`gemini-2.5-flash`).
  - A fusão reduz em **50%** o consumo de tokens de entrada e o uso de RPM na Etapa 3, mantendo validação rigorosa por JSON Schema (Constituição Princípio II).
- **Alternatives considered**:
  - Manter 2 chamadas separadas enviando apenas o JSON extraído na 2ª chamada (sem `cleanTexts`): rejeitado porque sem o texto-fonte o avaliador não consegue verificar fidelidade às fontes nem detectar alucinações.

## 2. Priorização de Domínios, Filtro de Ruído e Amostragem Multi-Query

- **Decision**: Executar todas as queries pendentes do tênis (evitando o `break` precoce após 6 URLs brutas nas primeiras 2 queries), filtrar URLs inválidas/ruidosas antes do download HTTP e ordenar candidatas por um score determinístico de autoridade + relevância textual, com exclusão de `tried_urls` em retentativas.
- **Rationale**:
  - Antes, `ResultsPerQuery = 3` com `MaxSourcesPerShoe = 6` encerrava a busca na 2ª query, ignorando queries específicas de entressola/solado geradas na Etapa 2.
  - Filtrar PDFs, redes sociais e páginas de categoria antes do `fetchAllBounded` economiza I/O de rede e evita páginas sem ficha técnica.
  - Excluir `tried_urls` em retentativas impede o bug onde 3 tentativas baixavam exatamente as mesmas 6 URLs.

## 3. Extração HTML Priorizada + `source_snippets` Leves (Zero HTML Bruto)

- **Decision**:
  1. No `PageFetcher`, validar `Content-Type: text/html`, remover elementos periféricos (`aside`, `form`, `iframe`, banners) e extrair prioritariamente blocos de especificações (`table`, `dl`, seletores `*spec*`/`*ficha*`) + `<main>`/`<article>` antes do corte em `maxTextBytes` (`12.000` bytes).
  2. Exigir que o LLM retorne até 8 `source_snippets` (`field`, `source_url`, `snippet` com `<= 240` caracteres) comprovando os dados extraídos.
- **Rationale**:
  - Respeita estritamente o Princípio IV da Constituição (descarte imediato de HTML e texto bruto), ocupando menos de `2 KB` por documento no MongoDB enquanto fornece lastro factual auditável para o Validador da Etapa 4.

## 4. Captura Oportunista de `image_url` (Etapa 1 + Fallback Etapa 3)

- **Decision**: Extrair `meta[property="og:image"]` / `meta[name="twitter:image"]` no `scraper/extract.go` durante o crawl inicial da Etapa 1 e, caso `sneaker.ImageURL` esteja vazio na Etapa 3, usar o `og:image` capturado pelo `PageFetcher` na página oficial/produto de maior score.
- **Rationale**: Aproveita o parse `goquery.Document` que já ocorre em memória tanto na Etapa 1 quanto na Etapa 3, com custo zero de requisições HTTP extras.

## 5. Separação entre Erros Transientes (`429`/`5xx`/`Canceled`) e Rollback de Qualidade

- **Decision**: Distinguir falhas de infraestrutura (rate-limit `429`, indisponibilidade temporária `5xx`, timeout de rede na API de busca/LLM, `context.Canceled`) de reprovações de qualidade de dados. Erros transientes chamam `ReleaseCollectionClaim` (retornando o status para `"generated queries"` sem incrementar `collection_attempts` e sem arquivar queries).
- **Rationale**: Impede que um limite de RPM do Gemini destrua permanentemente o progresso de um tênis marcando-o como `collection_failed` após 3 erros `429`.
