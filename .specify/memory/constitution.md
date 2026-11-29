<!--
Sync Impact Report
- Version change: 1.1.1 -> 1.2.0
- Modified principles: Refined Principles I-VI to focus strictly on non-functional requirements and architectural constraints without listing individual product features
- Added sections: Padrões Já Existentes no Código Atual (within Restrições Arquiteturais e Padrões Existentes)
- Removed sections: Feature-level descriptions from the architecture stack table
- Follow-up TODOs: None
-->
# Trainki Constitution

## Core Principles

### I. Qualidade de Código, Entrega Sólida e Concisa
Todo código DEVE priorizar clareza, coesão e simplicidade estrutural, evitando abstrações especulativas (YAGNI) e duplicação de lógica. Funções e métodos DEVEM ter responsabilidade única, aninhamento raso e retornos antecipados. Em Go, erros NUNCA podem ser silenciados: DEVEM ser tratados ou propagados com contexto claro, e toda entrada externa na API REST (Gin) DEVE passar por binding e validação estrita antes de atingir regras de negócio ou persistência.

### II. Idempotência e Confiabilidade de Pipeline (NÃO NEGOCIÁVEL)
Todas as etapas assíncronas e endpoints de controle operacional (`start`/`stop`) DEVEM ser estritamente idempotentes. Reexecuções sobre a mesma chave canônica (ex.: URL normalizada ou identificador de entidade) DEVEM convergir para o mesmo estado final sem duplicar registros nem corromper estados, utilizando operações atômicas de *upsert* no MongoDB e cancelamento seguro via `context.Context`. Toda chamada ao LLM para extração DEVE exigir *Structured Outputs* (JSON Schema) validado antes da persistência; falhas de schema ou avaliação agêntica DEVEM acionar rollback controlado sem gravar dados parciais.

### III. Desacoplamento de Provedores e Contratos Claros
Serviços externos de busca e inteligência artificial DEVEM ser isolados atrás de interfaces Go explícitas (`SearchProvider` e `LLMProvider`). O núcleo de domínio e os workers NÃO PODEM depender diretamente de SDKs concretos de provedores externos, garantindo substituição segura por injeção de dependência e testabilidade determinística por mocks/fakes.

### IV. Precisão de Dados, Privacidade e Armazenamento Enxuto
Pontuações numéricas normalizadas DEVEM ser persistidas exclusivamente como inteiros no intervalo `0–100`, eliminando imprecisões de ponto flutuante em consultas de intervalo no MongoDB. Payloads HTML e textos brutos coletados durante o scraping DEVEM ser descartados imediatamente após a extração estruturada, mantendo o banco de dados enxuto e restrito a dados estruturados, estados de execução e vetores semânticos (`$vectorSearch`, métrica `cosine`, `768` dimensões).

### V. Segurança de Sessão e Observabilidade em Tempo Real
A autenticação DEVE utilizar JWT armazenado em cookies com flags `HttpOnly`, `Secure` e `SameSite=Lax`, operando com frontend e API sob o mesmo domínio raiz em produção para mitigar ataques XSS e CSRF. Toda transição de estado do pipeline e todo rollback executado pelo avaliador agêntico DEVEM emitir logs estruturados e ser transmitidos em tempo real via Server-Sent Events (SSE), com controle operacional exposto via REST `POST`.

### VI. Compatibilidade de APIs, Limites de Serviços e Migrações Seguras
Toda evolução do sistema DEVE preservar a compatibilidade retroativa das APIs públicas (rotas REST, contratos JSON, eventos SSE e formato de cookies), vedando quebras de contrato sem versionamento explícito. A implementação DEVE respeitar estritamente os limites atuais dos serviços definidos na arquitetura, sem introduzir novos serviços ou acoplamentos fora do escopo estabelecido. Toda migração de banco de dados no MongoDB (coleções, esquemas documentais, índices ou índices vetoriais) DEVE contar com um plano de rollback documentado e verificável antes de ser aplicada.

## Restrições Arquiteturais e Padrões Existentes

### Restrições Arquiteturais
- **Backend & API**: Golang + Gin para API REST, binding/validação de payloads, middlewares de autenticação e endpoints de controle.
- **Comunicação em Tempo Real**: Server-Sent Events (SSE) para streaming de status/logs estruturados e REST `POST` para comandos operacionais (`start`/`stop`).
- **Crawler & Scraper**: Golang (`colly`, `goquery`) com controle de concorrência, rate-limiting, `cookiejar` e normalização de URLs.
- **Autenticação**: JWT em cookie `HttpOnly`, `Secure`, `SameSite=Lax`.
- **Frontend**: React.js + TailwindCSS (empacotado com Vite).
- **Banco Documental & Vetorial**: MongoDB para dados estruturados e estados; MongoDB Atlas Vector Search (`$vectorSearch`, métrica `cosine`, `768` dimensões).
- **LLM & Embeddings**: Google Gemini (Pro) + Gemini Embeddings (`768` dimensões) atrás da interface `LLMProvider`.
- **Search API**: Interface Go `SearchProvider` (iniciando com Google Custom Search via HTTP).
- **Infraestrutura**: Containerização via Docker para backend, frontend e workers.

### Padrões Já Existentes no Código Atual
- **Estrutura Go (`sistemaTenis`, Go `1.25.1`)**: Organização em `cmd/` (entrypoints), `internal/` (pacotes de domínio e processamento como `models`, `product`, `crawler`, `scraper`, `data`, `promptGenerator`, `queryGenerator`) e `repository/` (camada de acesso ao MongoDB com `go.mongodb.org/mongo-driver/v2`).
- **Configuração de Ambiente**: Variáveis sensíveis (como `MONGOSTRING`) carregadas via `.env` com `github.com/joho/godotenv`.
- **Deduplicação e Normalização no Crawler**: Remoção de fragmentos de URL (`NormalizeURL`), limite explícito de páginas visitadas (`CanVisit`) e pré-carregamento de chaves já persistidas via projeção BSON (`ProjectionAny` + `BsonToMap`) antes do despacho de scraping.
- **Frontend (`web/SistemaTenis/`)**: Projeto Vite + React 19 com `oxlint` configurado para análise estática.

## Portões de Qualidade e Conformidade

Toda entrega técnica DEVE atender aos seguintes portões antes de ser considerada concluída:

- **Execução Obrigatória de Testes**: As suítes de testes unitários e de integração já configuradas no repositório DEVEM ser executadas e passar integralmente antes de qualquer conclusão de entrega ou merge.
- **Verificação de Idempotência**: Operações de coleta, extração, indexação vetorial e controle de pipeline DEVEM possuir testes automatizados que comprovem convergência de estado sem duplicidade em execuções repetidas.
- **Contratos e Schemas**: Alterações nas interfaces `SearchProvider` ou `LLMProvider`, nos JSON Schemas de *Structured Outputs*, nas APIs públicas ou na escala inteira `0–100` DEVEM ser acompanhadas de testes de contrato/validação preservando compatibilidade retroativa.
- **Higiene de Persistência e Migrações**: Nenhuma alteração pode persistir HTML/texto bruto no MongoDB ou alterar a dimensionalidade (`768`) e métrica (`cosine`) do índice vetorial sem plano de migração e rollback documentado.
- **Segurança e Observabilidade**: Endpoints protegidos DEVEM validar o cookie JWT e qualquer transição de estado ou rollback DEVE emitir eventos estruturados no canal SSE.

## Governance

Esta Constituição prevalece sobre todas as demais práticas, guias informais ou decisões pontuais do repositório. Qualquer exceção técnica temporária exige justificativa explícita no plano de implementação e prazo definido para resolução.

- **Procedimento de Emenda**: Alterações nesta Constituição DEVEM ser propostas de forma explícita, documentando o impacto sobre princípios existentes, contratos de dados e arquitetura, e atualizando o histórico de versão.
- **Política de Versionamento**: Segue versionamento semântico (`MAJOR.MINOR.PATCH`): `MAJOR` para remoção ou redefinição incompatível de princípios ou restrições arquiteturais; `MINOR` para adição de princípio/seção ou expansão material de regras; `PATCH` para esclarecimentos, correções textuais e ajustes sem impacto normativo.
- **Conformidade Contínua**: Revisões de código, especificações (`/speckit-specify`), planos (`/speckit-plan`) e tarefas (`/speckit-tasks`) DEVEM validar aderência integral aos Princípios I–VI, às Restrições Arquiteturais e aos Padrões Existentes.

**Version**: 1.2.0 | **Ratified**: 2026-11-28 | **Last Amended**: 2026-11-28
