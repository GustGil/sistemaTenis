# Feature Specification: Chat de Recomendação com IA (RAG) e Completude da Seção 3.4

**Feature Branch**: `008-rag-recommendation-chat`  
**Created**: 2026-11-28  
**Status**: Draft  
**Input**: User description: "leia o docs/PRD.md, faça a especificação da seção 3.4, garanta qualidade de codigo e idepotencia, planejando teste unitarios antes de passar para a proxima etapa"

## Clarifications

### Session 2026-11-28

- Q: O endpoint do Chat de Recomendação com IA (RAG) deve exigir usuário autenticado ou ser público? → A: Protegido por autenticação (`RequireAuth` via cookie JWT `HttpOnly`, acessível a `user` e `admin`).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Recomendação Conversacional Fundamentada via RAG (Priority: P1)

Como usuário autenticado da plataforma, quero enviar uma descrição em linguagem natural das minhas preferências e necessidades de uso (ex.: *"quero um tênis leve, muito macio para corrida longa e com boa aderência no piso molhado"*) e receber recomendações fundamentadas em modelos reais do catálogo (`"vectorized"`) e no glossário de tecnologias (`technology_glossary`), para escolher o tênis ideal com transparência técnica.

**Why this priority**: O Chat de Recomendação com IA (RAG) é a única funcionalidade da Seção 3.4 do PRD ainda não implementada no backend; as demais (Auth JWT, CRUD, Filtros, Comparador e Guias de Cuidado) já estão operacionais e precisam ser integradas a essa capacidade final.

**Independent Test**: Pode ser testada enviando consultas em linguagem natural para o endpoint conversacional com provedores mockados de embedding, busca vetorial (`shoe` + `technology_glossary`) e síntese LLM, verificando que o sistema gera o embedding de 768 dimensões, recupera candidatos reais, sintetiza uma resposta estruturada com justificativas técnicas e não inventa modelos fora do contexto recuperado.

**Acceptance Scenarios**:

1. **Given** um usuário autenticado e modelos vetorizados (`"vectorized"`) no catálogo acompanhados do glossário de tecnologias, **When** o usuário envia uma consulta em linguagem natural descrevendo suas preferências, **Then** o sistema converte a consulta em vetor de 768 dimensões, executa busca vetorial em `shoe` e `technology_glossary`, envia os candidatos Top-K para síntese e retorna uma recomendação estruturada citando apenas modelos e tecnologias recuperados.
2. **Given** uma consulta idêntica enviada repetidamente pelo usuário, **When** o fluxo de recomendação executa múltiplas vezes, **Then** a operação é estritamente idempotente e livre de efeitos colaterais no catálogo (nenhum registro é criado, alterado ou duplicado no banco).
3. **Given** nenhuma correspondência encontrada na busca vetorial (catálogo vazio ou filtros muito restritivos), **When** a consulta é processada, **Then** o sistema retorna uma resposta clara informando ausência de candidatos compatíveis sem alucinar modelos inexistentes.

---

### User Story 2 - Pré-filtros Estruturados e Validação Estrita de Entrada (Priority: P2)

Como usuário da plataforma, quero poder combinar minha consulta em linguagem natural no chat RAG com pré-filtros opcionais (categoria/modalidade, marca e faixa de preço), recebendo validação clara em entradas inválidas, para refinar a recomendação sem perder precisão.

**Why this priority**: O PRD (Seção 4.2) prevê explicitamente a aplicação de pré-filtros de preço, marca ou modalidade junto ao `$vectorSearch`, além da validação rigorosa de payloads antes de atingir regras de negócio.

**Independent Test**: Pode ser testada enviando requisições com pré-filtros válidos (verificando que são repassados ao estágio de busca vetorial) e requisições inválidas (mensagem vazia, `top_k` fora de limites, faixa de preço invertida `min > max`), confirmando rejeição imediata com erro de validação sem acionar o provedor de IA.

**Acceptance Scenarios**:

1. **Given** uma consulta válida acompanhada de pré-filtros opcionais (`category`, `brand`, `min_price_cents`, `max_price_cents`), **When** o chat RAG processa a requisição, **Then** os pré-filtros são aplicados na consulta vetorial de tênis `"vectorized"` retornando apenas candidatos compatíveis.
2. **Given** uma requisição com mensagem vazia/muito longa, `min_price_cents > max_price_cents` ou limite `top_k` inválido, **When** a camada HTTP valida o payload, **Then** rejeita a requisição com erro explícito de validação (`400 Bad Request`) antes de chamar provedores externos.

---

### User Story 3 - Qualidade, Desacoplamento e Cobertura de Testes da Seção 3.4 (Priority: P2)

Como mantenedor do sistema, quero que toda a camada de recomendação RAG seja desacoplada por interfaces explícitas e acompanhada de suíte completa de testes unitários determinísticos (cobrindo validação de entrada, pré-filtros, busca vetorial, síntese estruturada, falhas de provedores e compatibilidade com os demais endpoints da Seção 3.4), antes de avançar para a próxima etapa do projeto.

**Why this priority**: Garante aderência rigorosa aos Princípios I, II, III e VI da Constituição e atende ao requisito explícito de planejar e validar testes unitários antes de avançar.

**Independent Test**: Pode ser testada executando a suíte unitária completa da camada RAG, repositório e handlers HTTP sem dependência de rede ou banco externo, comprovando 100% de passagem determinística.

**Acceptance Scenarios**:

1. **Given** falha no provedor de embeddings, na busca vetorial ou no provedor LLM de síntese, **When** o serviço RAG processa uma consulta, **Then** nenhum erro é silenciado e o sistema propaga falha controlada e rastreável sem corromper dados.
2. **Given** todos os endpoints existentes da Seção 3.4 (Auth, CRUD, Filtros, Comparador, Guias de Cuidado) e o novo endpoint de Chat RAG, **When** os testes unitários executam, **Then** todos os contratos públicos preservam compatibilidade retroativa e passam integralmente.

---

### Edge Cases

- O que acontece quando o texto do usuário excede o tamanho razoável ou contém apenas espaços em branco? A validação de entrada DEVE rejeitar imediatamente com erro `400` sem consumir cota do provedor de embeddings/LLM.
- O que acontece quando a busca vetorial de `shoe` retorna candidatos, mas `technology_glossary` retorna vazio (ou vice-versa)? O serviço DEVE continuar de forma resiliente com o contexto disponível, sem falhar se pelo menos os tênis candidatos forem recuperados (e se ambos forem vazios, retornar recomendação vazia explicativa).
- O que acontece quando um usuário não autenticado tenta acessar o Chat RAG? A rota DEVE exigir autenticação via cookie JWT `HttpOnly` (`401 Unauthorized` quando ausente/inválido), permitindo acesso a usuários comuns (`user`) e administradores (`admin`).

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O sistema DEVE expor um endpoint conversacional protegido por autenticação JWT em cookie `HttpOnly` para recomendação de tênis via RAG (`POST /api/v1/chat/recommendations`).
- **FR-002**: O sistema DEVE validar estritamente o payload de entrada (mensagem não vazia e com limite máximo de caracteres, faixa de preço consistente `min_price_cents <= max_price_cents`, `top_k` limitado dentro de faixa segura) antes de invocar qualquer serviço externo.
- **FR-003**: O sistema DEVE gerar o embedding de `768` dimensões da consulta do usuário através da interface desacoplada `EmbeddingProvider` e validar dimensionalidade/finitude do vetor antes da consulta.
- **FR-004**: O sistema DEVE estender o repositório de tênis com busca semântica vetorial (`$vectorSearch`, índice `idx_shoe_embedding`, `cosine`, `768` dimensões) restrita a tênis em status `"vectorized"` e com suporte a pré-filtros opcionais (`category`, `brand`, `min_price_cents`, `max_price_cents`).
- **FR-005**: O sistema DEVE consultar em conjunto os candidatos de tênis `"vectorized"` e as entradas relevantes de `technology_glossary` (`VectorSearch`), injetando ambos no contexto do provedor LLM desacoplado (`RecommendationLLM`) para gerar uma resposta fundamentada com *Structured Output* (JSON Schema) contendo explicação textual e lista de modelos recomendados com justificativa.
- **FR-006**: O fluxo do Chat RAG DEVE ser estritamente idempotente e somente leitura sobre o catálogo (sem criar ou alterar documentos em `shoe` ou `technology_glossary`).
- **FR-007**: O sistema DEVE preservar integralmente os contratos e testes dos endpoints já existentes da Seção 3.4 (Auth, CRUD, Listagem/Filtros, Comparador e Guias de Cuidado) e incluir testes unitários completos para o serviço RAG, repositório vetorial e handler HTTP antes de encerrar a etapa.

### Key Entities

- **Requisição de Recomendação (RecommendationRequest)**: Consulta em linguagem natural do usuário, pré-filtros opcionais (`category`, `brand`, `min_price_cents`, `max_price_cents`) e quantidade máxima de candidatos (`top_k`).
- **Resposta de Recomendação (RecommendationResponse)**: Síntese explicativa fundamentada pelo LLM, lista estruturada dos tênis recomendados (ID, nome, marca, categoria, preço, ratings e justificativa técnica) e tecnologias do glossário relacionadas.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% das recomendações retornadas pelo Chat RAG utilizam exclusivamente tênis `"vectorized"` e tecnologias recuperadas via `$vectorSearch`, sem alucinação de IDs inexistentes.
- **SC-002**: 100% das entradas inválidas (mensagem vazia, faixa de preço invertida, `top_k` inválido ou usuário não autenticado) são rejeitadas antes de acionar provedores externos de IA.
- **SC-003**: Execuções repetidas com a mesma consulta convergem sem efeitos colaterais no banco (`0` mutações no catálogo).
- **SC-004**: Toda a suíte de testes unitários da Seção 3.4 (serviço RAG, validação de entrada, construção de `$vectorSearch`, tratamento de falhas e contratos HTTP) executa de forma determinística e passa integralmente antes de avançar para a próxima etapa.

## Assumptions

- Os índices Atlas Vector Search (`idx_shoe_embedding` e `idx_glossary_embedding`, `cosine`, `768d`) definidos na Etapa 5 (`006-vectorization-rag-engine`) serão utilizados pelas agregações `$vectorSearch`.
- Os demais requisitos da Seção 3.4 do PRD (Autenticação JWT `HttpOnly`, CRUD genérico, Listagem com filtros combinados, Comparador lado a lado e Módulo de Cuidados `care_guides`) já estão implementados e serão preservados e validados em conjunto na suíte de testes.
