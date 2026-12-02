# Implementation Plan: Evolução do Recomendador IA, Busca por Modalidade, Comparador, Pipeline de Coleta e Governança Admin

**Branch**: `010-rag-modalities-admin-evolution` | **Date**: 2026-12-02 | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/010-rag-modalities-admin-evolution/spec.md)

**Input**: Feature specification from `/specs/010-rag-modalities-admin-evolution/spec.md`

## Summary

Evoluir a plataforma TRAINKI® em quatro frentes integradas mantendo total retrocompatibilidade das APIs `/api/v1`:
1. **Pipeline & Produto (`RF01`, `RF02`)**: extração enriquecida (descrição editorial, modalidades padronizadas, atletas com foto e resumo *"Tênis ideal para..."*), fila `HUMAN_VERIFICATION` para conflitos/dados incompletos e aba administrativa de revisão (aprovar → catálogo + vetorização; reprovar → nova coleta).
2. **Catálogo & Comparador (`RF03`, `RF04`)**: filtragem por modalidade (`GET /api/v1/sneakers?modality=&search=` e `GET /api/v1/sneakers/modalities`), barra visual de modalidades e comparador lado a lado (2 a 4 modelos) com destaque de vencedor geral (*"Melhor Escolha"*), vencedor por atributo e pares sugeridos.
3. **Motor RAG & Chat (`/chat`) (`RF05`–`RF08`)**: sessões persistidas para usuários autenticados, no máximo 1 rodada de qualificação, query rewriting + pré-filtros + re-ranking por `similarity_threshold` dinâmico, bônus comercial restrito ao desempate sem inflar `%` de aderência, cardinalidade dinâmica (`1`/`2`/`3`), fontes, feedback *Útil*/*Não útil* e painel lateral Raio-X exclusivo para admins.
4. **Governança Admin em Tempo Real & UI/UX (`RF09`–`RF11`)**: `system_settings` lido em tempo real sem redeploy, aba de Auditoria de Conversas (5 filtros + inspeção completa de chunks/tokens/latência) e revisão transversal de UI/UX em todas as telas.

## Technical Context

**Language/Version**: Go `1.26` (backend API & workers) + JavaScript/React `19` (frontend Vite `8` + TailwindCSS `4`)
**Primary Dependencies**: `gin-gonic/gin`, `go.mongodb.org/mongo-driver/v2`, `google.golang.org/genai`, `colly`, `goquery`, `motion`, `oxlint`
**Storage**: MongoDB / MongoDB Atlas Vector Search (`shoe` com `idx_shoe_embedding` 768d cosine, `technology_glossary`, novas coleções `system_settings`, `chat_sessions`, `chat_turns`)
**Testing**: `go test ./...` (mocks/fakes determinísticos) + `node --test web/SistemaTenis/src/utils/frontend.test.js` + `oxlint` + `vite build`
**Target Platform**: Linux containers (Docker / Render) para API + Nginx SPA, desenvolvimento local Windows/PowerShell
**Project Type**: Web application (Go REST API + React SPA)
**Performance Goals**: Filtragem por modalidade `< 500ms`; leitura de `system_settings` em `< 20ms` por requisição; streaming SSE em tempo real no `/admin`
**Constraints**: Retrocompatibilidade das rotas `/api/v1`; nenhum dado bruto HTML persistido no MongoDB; `rag_diagnostics` oculto para não-admins no backend
**Scale/Scope**: Catálogo de centenas a poucos milhares de tênis; 11 requisitos funcionais (`RF01`–`RF11`) cobrindo backend, pipeline, RAG, admin e UI/UX

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I. Qualidade de Código, Entrega Sólida e Concisa**: PASS — binding/validação estrita em Gin (`limit`, `similarity_threshold` `0.30..0.95`, `feedback` enum) e helpers pequenos sem duplicação.
- **II. Idempotência e Confiabilidade de Pipeline**: PASS — `HUMAN_VERIFICATION` isolado no mesmo documento `shoe` com transição atômica ao aprovar/reprovar; extração enriquecida via *Structured Outputs* JSON Schema.
- **III. Desacoplamento de Provedores e Contratos Claros**: PASS — query rewriting e qualificação isolados atrás de interfaces Go em `internal/llm/` e `internal/rag/`, testáveis via mocks.
- **IV. Precisão de Dados, Privacidade e Armazenamento Enxuto**: PASS — embeddings mantidos em `768` dimensões (`cosine`); ratings em inteiros `0–100`; sem persistência de HTML bruto.
- **V. Segurança de Sessão e Observabilidade em Tempo Real**: PASS — `/chat` e feedback exigem JWT em cookie `HttpOnly`; `rag_diagnostics`, `/admin/settings`, `/admin/chat-audits` e `/pipeline/human-verification` restritos a `role=admin`; aprovações/reprovações emitem eventos SSE.
- **VI. Compatibilidade de APIs, Limites de Serviços e Migrações Seguras**: PASS — estende `/api/v1/sneakers` sem quebrar contratos antigos; novas coleções (`system_settings`, `chat_sessions`, `chat_turns`) e novos campos em `shoe` são aditivos e reversíveis.

*Post-Design Re-check*: Todos os artefatos de Fase 1 (`data-model.md`, `contracts/api-v1.md`, `quickstart.md`) preservam integralmente os Princípios I–VI.

## Project Structure

### Documentation (this feature)

```text
specs/010-rag-modalities-admin-evolution/
├── plan.md              # This file (/speckit-plan command output)
├── research.md          # Phase 0 output (/speckit-plan command)
├── data-model.md        # Phase 1 output (/speckit-plan command)
├── quickstart.md        # Phase 1 output (/speckit-plan command)
├── contracts/
│   └── api-v1.md        # Phase 1 REST & payload contracts
└── tasks.md             # Phase 2 output (/speckit-tasks command - NOT created by /speckit-plan)
```

### Source Code (repository root)

```text
cmd/
└── api/main.go                          # Wiring de settings, chat audit e human verification

internal/
├── models/models.go                     # AthleteRef, modalities, ideal_for, HUMAN_VERIFICATION, SystemSettings, ChatSession/Turn
├── product/storage.go                   # Filtros modality/search, contagem modalidades, fila HUMAN_VERIFICATION
├── collector/ & validator/              # Extração enriquecida (RF01) e retenção HUMAN_VERIFICATION (RF02)
├── llm/                                 # Structured outputs enriquecidos, query rewriting, qualificação e contagem de tokens
├── rag/                                 # Motor RAG multi-turno, guardrails em tempo real, cardinalidade 1/2/3 e diagnósticos
├── settings/                            # Repositório/serviço de system_settings (runtime guardrails & regras comerciais)
├── audit/                               # Repositório/serviço de chat_sessions, chat_turns e filtros de auditoria
└── api/handlers/                        # Endpoints de modalidades, comparação, chat+feedback, human-verification, settings, audits

web/SistemaTenis/src/
├── api/client.js                        # Clientes REST para modalidades, feedback, human-verification, settings e audits
├── pages/
│   ├── CatalogPage.jsx                  # Barra visual de modalidades + filtros combinados
│   ├── SneakerDetailPage.jsx            # Badges de modalidade, descrição rica e seção Atletas
│   ├── ComparePage.jsx                  # Cards lado a lado, vencedor geral/atributo, Ideal Para e pares sugeridos
│   ├── ChatPage.jsx                     # Qualificação, aderência %, fontes, feedback e Raio-X lateral (admin)
│   └── PipelineDashboard.jsx            # Abas Verificação Humana, Guardrails & Regras e Auditoria de Conversas
└── components/                          # Componentes compartilhados revisados para UI/UX (RF11)
```

**Structure Decision**: Manter a arquitetura existente Go modular em `internal/` + SPA React em `web/SistemaTenis/src/`, adicionando apenas os pacotes coesos `internal/settings` e `internal/audit` sem introduzir novos serviços ou processos externos.

## Complexity Tracking

Nenhuma violação à Constituição identificada; não há necessidade de exceções justificadas.
