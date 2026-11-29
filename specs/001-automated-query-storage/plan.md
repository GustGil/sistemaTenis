# Implementation Plan: Armazenamento Automatizado de Queries de Busca

**Branch**: `001-automated-query-storage` | **Date**: 2026-11-28 | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/001-automated-query-storage/spec.md)

**Input**: Feature specification from `/specs/001-automated-query-storage/spec.md`

## Summary

Implementar o fluxo automatizado da Etapa 2 para gerar consultas de busca via Google Gemini (*Structured Outputs* em JSON Schema) para tênis com status `"pending"` e persistir cada query como documento independente na coleção `search_queries` do MongoDB com referência obrigatória (`sneaker_id`) ao tênis na coleção `shoe`. A solução reutiliza os pacotes existentes (`repository`, `internal/models`, `internal/promptGenerator`, `internal/queryGenerator`, `cmd/searchAgent`), introduz a interface `LLMProvider` para desacoplamento, garante idempotência via normalização + índice único parcial + *upsert* atômico, suporta arquivamento em regenerações e isola falhas por tênis.

## Technical Context

**Language/Version**: Go `1.25.1` (módulo `sistemaTenis`)  
**Primary Dependencies**: `go.mongodb.org/mongo-driver/v2 v2.8.0`, `github.com/joho/godotenv v1.5.1`, SDK oficial Google Gemini (`google.golang.org/genai`) atrás de interface `LLMProvider`  
**Storage**: MongoDB (`SneakerDB`), coleções `shoe` (existente) e `search_queries` (nova, com índices únicos parciais)  
**Testing**: `go test` (testes unitários determinísticos com mocks/fakes de `LLMProvider` e `QueryRepository`, e testes de integração de repositório MongoDB)  
**Target Platform**: Serviço CLI/Worker em Go (Linux/Windows/Docker) reutilizável por futura API Gin  
**Performance Goals**: Processamento em lote com timeout/contexto por item, deduplicação em memória $O(n)$ e `BulkWrite`/upserts em lote por tênis  
**Constraints**: Idempotência estrita, *Structured Outputs* obrigatórios (JSON Schema), sem espelhamento de array em `shoe`, preservação retroativa da Etapa 1 (`cmd/basicCollector`)  
**Scale/Scope**: ~15 queries por tênis por execução; processamento em lote configurável de tênis `"pending"`

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **I. Qualidade de Código, Entrega Sólida e Concisa**: **PASS** — Funções curtas, tratamento explícito de erros em Go (removendo `panic` do fluxo de geração), validação de entrada antes da persistência.
- **II. Idempotência e Confiabilidade de Pipeline**: **PASS** — Chave canônica `(sneaker_id, normalized_query)`, índice único parcial, *upsert* idempotente, *Structured Outputs* (JSON Schema) obrigatórios e isolamento de falhas sem gravação parcial.
- **III. Desacoplamento de Provedores**: **PASS** — Interface `LLMProvider` em `internal/llm/` isola o SDK do Gemini do domínio e do worker.
- **IV. Precisão de Dados, Privacidade e Armazenamento Enxuto**: **PASS** — Armazena apenas queries estruturadas e metadados; nenhum HTML/texto bruto persistido.
- **V. Segurança de Sessão e Observabilidade**: **PASS** — Escopo sem endpoints HTTP/cookie (mantido para entrega dedicada), mas emite `PipelineEvent` estruturado pronto para logs e futuro canal SSE.
- **VI. Compatibilidade de APIs, Limites de Serviços e Migrações Seguras**: **PASS** — Preserva `models.Tenis` e o fluxo `cmd/basicCollector`; documenta plano de rollback completo da coleção `search_queries` e seus índices em [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/001-automated-query-storage/data-model.md).
- **Portões de Qualidade (Testes)**: **PASS** — Suítes unitárias e de integração planejadas via `go test ./...`.

*Reavaliação pós-Phase 1*: Todos os artefatos (`research.md`, `data-model.md`, `contracts/`, `quickstart.md`) permanecem 100% conformes sem violações.

## Project Structure

### Documentation (this feature)

```text
specs/001-automated-query-storage/
├── plan.md              # This file (/speckit-plan command output)
├── research.md          # Phase 0 output (/speckit-plan command)
├── data-model.md        # Phase 1 output (/speckit-plan command)
├── quickstart.md        # Phase 1 output (/speckit-plan command)
├── contracts/           # Phase 1 output (/speckit-plan command)
│   └── query-generation-contracts.md
└── tasks.md             # Phase 2 output (/speckit-tasks command - NOT created by /speckit-plan)
```

### Source Code (repository root)

```text
cmd/
└── searchAgent/
    └── main.go                      # Entrypoint CLI atualizado com context.Context e injeção de dependências

internal/
├── llm/
│   ├── provider.go                  # Interface LLMProvider
│   └── gemini.go                    # Implementação Google Gemini com Structured Outputs (JSON Schema)
├── models/
│   └── models.go                    # Preserva Tenis e adiciona SearchQuery + constantes de status
├── promptGenerator/
│   ├── prompt.go                    # Refatorado para gerar prompt estruturado reutilizável (corrigindo ordem de campos)
│   └── prompt_test.go               # Testes unitários do prompt
├── queryStorage/
│   ├── repository.go                # Interface QueryRepository + implementação MongoDB (índices, upsert, archive, find)
│   └── repository_test.go           # Testes de integração / contrato do repositório
└── queryGenerator/
    ├── events.go                    # Eventos estruturados de transição e falha (PipelineEvent)
    ├── queryGenerator.go            # Serviço orquestrador idempotente (normalização, deduplicação, isolamento de falhas)
    └── queryGenerator_test.go       # Testes unitários com mocks de LLMProvider e QueryRepository

repository/
└── repository.go                    # Preserva funções existentes + corrige Disconnect()
```

**Structure Decision**: Mantém a estrutura Go existente (`cmd/`, `internal/`, `repository/`) sem criar serviços externos adicionais, isolando provedor LLM (`internal/llm`) e persistência de queries (`internal/queryStorage`) em pacotes coesos.

## Complexity Tracking

Nenhuma violação à Constituição identificada.
