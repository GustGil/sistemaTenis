# Gap Analysis — Trainki (Sistema Tênis)
# Gap Analysis — Trainki (Sistema Tênis)

**Data da Análise:** 2026-11-28  
**Referência:** [PRD.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/docs/PRD.md)  
**Escopo:** Inventário completo da estrutura atual do repositório (Backend Go, Models, Persistência MongoDB, Integrações LLM/Search, Frontend React e Infraestrutura) comparado aos requisitos do PRD.

---

## 1. Resumo Executivo

O repositório encontra-se atualmente na **Fase 1 (Base)** descrita na Seção 6 do PRD, operando exclusivamente via **executáveis CLI** (`cmd/basicCollector` e `cmd/searchAgent`) sem servidor HTTP/API, sem integração com Google Gemini ou Google Custom Search, e com o frontend ainda no template padrão do Vite + React.

| Domínio | Status Geral | Observação Principal |
| --- | --- | --- |
| **Crawler & Scraper (Etapa 1)** | `[Implementado]` | `Crawler` e `Scraper` isolados por instância (`c.Clone()`), normalização canônica, descarte de HTML bruto e testes `httptest` |
| **MongoDB (Persistência Base)** | `[Implementado]` | `MongoShoeRepository` com índice único `uniq_shoe_url`, *insert-if-absent* (`UpsertBasic`) e CRUD completo (`GetByID`, `Update`, `DeleteByID`) |
| **Geração de Queries (Etapa 2)** | `[Implementado]` | Serviço `queryGenerator`, `LLMProvider` (Gemini Structured Outputs), `queryStorage` (`search_queries` com `sneaker_id`) e CLI `cmd/searchAgent` |
| **API Backend (Go + Gin) & Auth** | `[Implementado]` | Servidor Gin (`cmd/api`), Auth JWT em cookie `HttpOnly` + RBAC (`RequireAdmin`), CRUD idempotente, filtros, comparador e guias de cuidado |
| **Collector Agêntico & Search API** | `[Implementado]` | `SearchProvider` (Google Custom Search), `PageFetcher` (`goquery` + descarte de HTML), `CollectorLLM` (extração + avaliação JSON Schema) e *worker pool* concorrente |
| **LLM Gemini, Ratings & Validação** | `[Implementado]` | `ValidateStructure` determinístico, `ValidatorRatingLLM` (coesão semântica + ratings inteiros `0–100` via JSON Schema) e *worker pool* `internal/validator/` |
| **RAG & Atlas Vector Search** | `[Não iniciado]` | Sem Gemini Embeddings (`768d`), sem coleção `technology_glossary` e sem `$vectorSearch` |
| **Dashboard Tempo Real (SSE/WS)** | `[Implementado]` | `pipeline.Controller` encadeando Etapas 2–5 (`start`/`stop`), controle granular por tênis (`pause`/`resume`/`rollback`) e streaming SSE (`/api/v1/pipeline/events`) protegidos por `admin` |
| **Frontend (React + TailwindCSS)** | `[Parcial]` | TailwindCSS configurado + Login Admin + Dashboard em Tempo Real (`6 tabelas por estado`, pausa e rollback granular); faltam catálogo público, comparador, chat RAG e guias de cuidado |
| **Infraestrutura (Docker)** | `[Não iniciado]` | Sem `Dockerfile` ou `docker-compose.yml` |

---

## 2. Inventário Atual do Repositório

### 2.1. Dependências Configuradas
- **Go (`go.mod`, Go `1.25.1`, módulo `sistemaTenis`)**:
  - `github.com/gocolly/colly v1.2.0` (crawling/scraping)
  - `github.com/joho/godotenv v1.5.1` (carregamento de `.env`)
  - `github.com/prathyushnallamothu/ollamago v1.0.0` (cliente Ollama — não alinhado ao Gemini do PRD)
  - `go.mongodb.org/mongo-driver v1.17.9` e `go.mongodb.org/mongo-driver/v2 v2.8.0`
- **Frontend (`web/SistemaTenis/package.json`)**:
  - `react` `^19.2.8`, `react-dom` `^19.2.8`, `vite` `^8.3.0`, `oxlint` `^1.81.0`, `autoprefixer` `^10.6.1`, `postcss` `^8.5.29` (sem `tailwindcss` instalado).

### 2.2. Mapa de Arquivos Existentes
| Caminho | Responsabilidade Atual |
| --- | --- |
| [cmd/basicCollector/main.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/cmd/basicCollector/main.go) | CLI que conecta ao MongoDB, executa `crawler.Init("https://www.nike.com/")` e `scraper.Init(...)` |
| [cmd/searchAgent/main.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/cmd/searchAgent/main.go) | CLI que conecta ao MongoDB e chama `queryGenerator.Init()` |
| [cmd/databaseTest/main.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/cmd/databaseTest/main.go) | Ponto de entrada vazio (`main()` sem implementação) |
| [internal/models/models.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/models/models.go) | Structs simples `Tenis` (`ID`, `Name`, `Price`, `Category`, `Url`, `Status`, `Prompt`) e `CrushionTech` |
| [repository/repository.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/repository/repository.go) | Conexão MongoDB (`Connect`, `Disconnect`, `GetDatabase`, `GetCollection`, `InsertAny`, `ProjectionAny`, `GetAnyByID`) |
| [internal/product/storage.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/product/storage.go) | `SaveBasic` (insere na coleção `shoe` do banco `SneakerDB`) e `GetShoesByParam` |
| [internal/crawler/service.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/crawler/service.go) | Orquestração do crawler, mapa de URLs já persistidas e `VisitOnce` |
| [internal/crawler/collector.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/crawler/collector.go) | Configuração do `colly.Collector` (cookie jar, rate limit, headers, extração de `a[href]`) |
| [internal/crawler/parse.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/crawler/parse.go) | Classificação de links (`IsProduct` via `/t/` + `shoe`, `IsNavLink` via `/w/`) e limite de 300 páginas (`CanVisit`) |
| [internal/crawler/storage.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/crawler/storage.go) | Armazenamento em memória (`productLinks`) com mutex |
| [internal/crawler/visitor.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/crawler/visitor.go) | Normalização de URL, deduplicação contra o banco (`shoeUrlList`) e despacho de visita |
| [internal/scraper/service.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/scraper/service.go) | Loop sobre URLs encontradas chamando `ScrapeProduct` e `product.SaveBasic` |
| [internal/scraper/collector.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/scraper/collector.go) | Configuração do `colly.Collector` para scraping de páginas de produto |
| [internal/scraper/extract.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/scraper/extract.go) | Extração HTML de preço, nome e categoria (seletores da Nike) e status `"pending"` |
| [internal/data/Data.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/data/Data.go) | `BsonToMap` para converter projeções BSON em `map[any]struct{}` |
| [internal/data/Text.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/data/Text.go) | `CleanCategory` mapeando categorias esportivas a partir de texto bruto |
| [internal/promptGenerator/prompt.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/promptGenerator/prompt.go) | Monta prompt `[]ollama.Message` solicitando 15 queries em JSON (`{"queries": []}`) |
| [internal/queryGenerator/queryGenerator.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/queryGenerator/queryGenerator.go) | Busca documento por ID vazio `""` e mantém chamada ao `ollamago` comentada |
| [web/SistemaTenis/src/App.jsx](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/web/SistemaTenis/src/App.jsx) | Template padrão de boas-vindas do Vite + React (contador de exemplo) |

---

## 3. Análise Detalhada de Gaps por Feature do PRD

### 3.1. Pipeline de Coleta e Enriquecimento de Dados (PRD Seção 3.1 e 3.2)

| Feature / Requisito do PRD | Status | Arquivos Atuais | O que falta construir |
| --- | --- | --- | --- |
| **Etapa 1: Crawler e Scraper básico** | `[Implementado]` | [cmd/basicCollector/main.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/cmd/basicCollector/main.go), [internal/crawler/](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/crawler/service.go), [internal/scraper/](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/scraper/extract.go), [internal/product/storage.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/product/storage.go) | Concluída via `002-idempotent-crawler-scraper`: `Crawler` e `Scraper` sem estado global, `c.Clone()` por URL, descarte de HTML bruto, *insert-if-absent* idempotente por URL canônica e `ConnectWithError`/`Disconnect()` corrigidos. |
| **Etapa 2: Geração de Queries (Gemini)** | `[Implementado]` | [cmd/searchAgent/main.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/cmd/searchAgent/main.go), [internal/llm/](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/llm/gemini.go), [internal/queryGenerator/](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/queryGenerator/queryGenerator.go), [internal/queryStorage/](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/queryStorage/repository.go), [internal/promptGenerator/prompt.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/promptGenerator/prompt.go) | Concluída via `001-automated-query-storage`: interface `LLMProvider` com Gemini (*Structured Outputs* JSON Schema), armazenamento idempotente em `search_queries` referenciando `sneaker_id`, arquivamento em regenerações, eventos estruturados e suíte de testes unitários/integração. |
| **Etapa 3: Collector Agêntico & Search API** | `[Implementado]` | [cmd/collector/main.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/cmd/collector/main.go), [internal/search/](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/search/google_cse.go), [internal/collector/](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/collector/service.go), [internal/collector/url_filter.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/collector/url_filter.go), [internal/llm/gemini.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/llm/gemini.go) | Concluída e otimizada via `004-agentic-collector`: interface `SearchProvider` (Serper/Google CSE), `FilterAndRankURLs` (bloqueio de PDF/social/listagens, ranking Tier 1/2/3 e rotação via `tried_urls`), `PageFetcher.FetchPage` (`Content-Type: text/html`, priorização de tabelas técnicas e fallback `og:image`), chamada única `ExtractAndEvaluateSpecs` (-50% tokens/RPM) com `source_snippets` (`<= 240` chars) e proteção contra `429`/erros transientes via `ReleaseCollectionClaim`. |
| **Etapa 4: Validação de Estrutura e Motor de Rating** | `[Implementado]` | [cmd/validator/main.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/cmd/validator/main.go), [internal/validator/](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/validator/service.go), [internal/llm/gemini.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/llm/gemini.go), [internal/product/storage.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/product/storage.go) | Concluída via `005-validation-rating-engine`: `ValidateStructure` determinístico, coesão semântica e ratings inteiros `0–100` (`GeminiProvider`), reivindicação atômica (`ClaimNextForValidation`), *rollback* limitado (`MaxRetries = 3`) e transição para `"data fully collected"`. |
| **Etapa 5: Vetorização (Embeddings)** | `[Implementado]` | [cmd/vectorizer/main.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/cmd/vectorizer/main.go), [internal/vectorizer/](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/vectorizer/service.go), [internal/glossary/](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/glossary/repository.go), [internal/llm/gemini.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/llm/gemini.go), [internal/product/storage.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/product/storage.go) | Concluída via `006-vectorization-rag-engine`: `EmbeddingProvider` (`768d` via `gemini-embedding-001`), texto canônico determinístico, `technology_glossary` idempotente, definições `$vectorSearch` (`cosine`, `768d`), *worker pool* com *rollback* limitado (`MaxRetries = 3`) e transição para `"vectorized"`. |
| **Máquina de Estados & Logs de Rollback** | `[Não iniciado]` | [internal/models/models.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/models/models.go) (apenas campo `Status string`) | Formalizar transições válidas (`pending` → `generated queries` → `collecting` → `data fully collected` → `vectorized`), regras de rollback e registro estruturado de histórico/eventos por produto. |

---

### 3.2. Orquestração e Dashboard em Tempo Real (PRD Seção 3.3)

| Feature / Requisito do PRD | Status | Arquivos Atuais | O que falta construir |
| --- | --- | --- | --- |
| **Streaming de Status em Tempo Real (SSE)** | `[Implementado]` | [internal/pipeline/controller.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/pipeline/controller.go), [internal/api/handlers/pipeline_handler.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/api/handlers/pipeline_handler.go) | Endpoint SSE (`GET /api/v1/pipeline/events`) transmitindo snapshot inicial e `PipelineEvent` estruturados em tempo real com limpeza segura de assinantes. |
| **Controles Operacionais (`start`/`stop`)** | `[Implementado]` | [internal/pipeline/controller.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/pipeline/controller.go), [internal/api/handlers/pipeline_handler.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/api/handlers/pipeline_handler.go) | Endpoints `POST /api/v1/pipeline/start`, `POST /api/v1/pipeline/stop` e `GET /api/v1/pipeline/status` idempotentes com `context.Context` cancelável e proteção RBAC `admin`. |

---

### 3.3. API Web e Funcionalidades de Negócio (PRD Seção 3.4)

| Feature / Requisito do PRD | Status | Arquivos Atuais | O que falta construir |
| --- | --- | --- | --- |
| **Servidor REST (Golang + Gin)** | `[Implementado]` | [cmd/api/main.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/cmd/api/main.go), [internal/api/router.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/api/router.go), [internal/api/response.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/api/response.go) | Servidor HTTP Gin com graceful shutdown, envelope JSON padronizado, healthcheck (`GET /health`) e separação estrita de camadas. |
| **Autenticação e Usuários (JWT em HttpOnly Cookie)** | `[Implementado]` | [internal/auth/](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/auth/service.go), [internal/api/middleware/auth.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/api/middleware/auth.go), [internal/api/handlers/auth_handler.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/api/handlers/auth_handler.go) | Cadastro (`bcrypt`), login com JWT em cookie `HttpOnly`/`SameSite=Lax`/`Secure` configurável, logout idempotente, `/auth/me` e RBAC `RequireAdmin`. |
| **CRUD Genérico (`CREATE`, `READ`, `UPDATE`, `DELETE`)** | `[Implementado]` | [internal/product/storage.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/product/storage.go), [internal/api/handlers/sneaker_handler.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/api/handlers/sneaker_handler.go) | CRUD completo no repositório e exposto via Gin (`POST` idempotente `201`/`200`, `GET`, `PUT`, `DELETE` com limpeza de `search_queries` por `sneaker_id`). |
| **Listagem e Busca Filtrada** | `[Implementado]` | [internal/product/storage.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/product/storage.go), [internal/api/handlers/sneaker_handler.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/api/handlers/sneaker_handler.go) | `GET /api/v1/sneakers` paginado com filtros combinados (`category`, `brand`, `min_price_cents`/`max_price_cents`, ratings inteiros `0–100`) e índice `idx_shoe_catalog_filter`. |
| **Comparador de Tênis** | `[Implementado]` | [internal/api/handlers/sneaker_handler.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/api/handlers/sneaker_handler.go) | `GET /api/v1/sneakers/compare?ids=...` comparando 2+ modelos distintos e destacando `winners` por atributo técnico. |
| **Chat de Recomendação com IA (RAG)** | `[Implementado]` | [internal/rag/service.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/rag/service.go), [internal/api/handlers/chat_handler.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/api/handlers/chat_handler.go), [internal/product/storage.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/product/storage.go), [internal/llm/gemini.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/llm/gemini.go) | `POST /api/v1/chat/recommendations` protegido por JWT `HttpOnly`, embedding `768d`, `$vectorSearch` em `shoe` (`"vectorized"` + pré-filtros) + `technology_glossary`, síntese JSON Schema anti-alucinação e suíte unitária completa. |
| **Módulo de Cuidados com Tênis** | `[Implementado]` | [internal/care/](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/care/repository.go), [internal/api/handlers/care_handler.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/api/handlers/care_handler.go) | Coleção `care_guides` e endpoint `GET /api/v1/care-guides` com filtro opcional por material. |

---

### 3.4. Modelagem de Dados e Banco Vetorial (PRD Seção 4)

| Feature / Requisito do PRD | Status | Arquivos Atuais | O que falta construir |
| --- | --- | --- | --- |
| **Coleção `sneakers` (Schema Completo)** | `[Parcial]` | [internal/models/models.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/models/models.go) | O model `Tenis` atual usa coleção `"shoe"` e possui apenas 7 campos simples (`Price` como `string`). Falta alinhar ao schema do PRD: `basic_info` (`name`, `brand`, `modality`, `price` numérico, `colorways`), `dimensions`, `technical_specs`, `ratings` (inteiros `0–100`), `search_queries`, `embedding` e `updated_at`. |
| **Coleções `users`, `care_guides`, `technology_glossary`** | `[Parcial]` | [internal/auth/repository.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/auth/repository.go), [internal/care/repository.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/care/repository.go) | `users` e `care_guides` implementadas com structs Go e índices únicos; falta `technology_glossary` para a Etapa 4 (RAG). |
| **MongoDB Atlas Vector Search (`$vectorSearch`)** | `[Não iniciado]` | — | Definir índice vetorial (`cosine`, `768` dimensões) no Atlas, popular `technology_glossary` e implementar pipelines de agregação `$vectorSearch`. |

---

### 3.5. Requisitos Não-Funcionais, Frontend e Infraestrutura (PRD Seções 2 e 5)

| Feature / Requisito do PRD | Status | Arquivos Atuais | O que falta construir |
| --- | --- | --- | --- |
| **Desacoplamento por Interfaces (`SearchProvider`, `LLMProvider`)** | `[Implementado]` | [internal/search/provider.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/search/provider.go), [internal/llm/provider.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/llm/provider.go), [internal/product/storage.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/product/storage.go), [internal/queryStorage/repository.go](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/internal/queryStorage/repository.go) | Interfaces `SearchProvider`, `LLMProvider`, `CollectorLLM`, `ShoeRepository` e `QueryRepository` implementadas e cobertas por testes unitários. |
| **Suítes de Testes Unitários e de Integração** | `[Parcial]` | `internal/crawler/`, `internal/scraper/`, `internal/product/`, `internal/llm/`, `internal/promptGenerator/`, `internal/queryGenerator/`, `internal/queryStorage/`, `internal/auth/`, `internal/pipeline/`, `internal/api/`, `internal/search/`, `internal/collector/` | Suítes de testes das Etapas 1–3 e API REST/Auth/SSE implementadas (`httptest`, mocks e integração MongoDB); faltam testes das Etapas 4–5 e Chat RAG. |
| **Frontend React.js + TailwindCSS** | `[Parcial]` | [web/SistemaTenis/package.json](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/web/SistemaTenis/package.json), [web/SistemaTenis/src/App.jsx](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/web/SistemaTenis/src/App.jsx) | Instalar e configurar TailwindCSS; construir roteamento, autenticação, catálogo com filtros, comparador lado a lado, chat IA (RAG), guias de cuidado e dashboard em tempo real consumindo SSE. |
| **Containerização Docker** | `[Implementado]` | [Dockerfile](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/Dockerfile), [web/SistemaTenis/Dockerfile](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/web/SistemaTenis/Dockerfile), [web/SistemaTenis/nginx.conf](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/web/SistemaTenis/nginx.conf), [docker-compose.yml](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/docker-compose.yml), [.env.example](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/.env.example) | Multi-stage `Dockerfile` Go 1.25 (API + 5 workers sob usuário não-root), `Dockerfile` Frontend (Node 22 + Nginx 1.27 com proxy `/api` e streaming SSE sem buffer) e `docker-compose.yml` com healthchecks e profile `workers`. |
| **CI/CD (GitHub Actions & GHCR)** | `[Implementado]` | [ci.yml](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/.github/workflows/ci.yml), [cd.yml](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/.github/workflows/cd.yml), [docker-compose.prod.yml](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/docker-compose.prod.yml) | Pipeline CI (`backend-test`, `frontend-test`, `docker-verify`, `security-scan` informativo) e CD (`cd.yml` com gate do `ci.yml`, publicação no `ghcr.io` e deploy condicional via VPS SSH ou PaaS Webhook). |
