# Feature Specification: Vetorização e Indexação Vetorial (Etapa 5)

**Feature Branch**: `006-vectorization-rag-engine`  
**Created**: 2026-11-28  
**Status**: Draft  
**Input**: User description: "leia o @PRD.md e verifique e especifique o necessario para realizar a etapa 5, de forma com que o codigo cumpra com os criterios de sucesso, sendo idepotente e escalavel"

## Clarifications

### Session 2026-11-28

- Q: De onde devem vir as entradas iniciais do glossário de tecnologias (`technology_glossary`) vetorizadas na Etapa 5? → A: Base curada e versionada no próprio sistema, sincronizada por *upsert* idempotente pela chave canônica única.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Vetorização Idempotente de Tênis Validados (Priority: P1)

Como operador da plataforma, quero que cada tênis que atingiu o status `"data fully collected"` tenha seus dados consolidados (identidade, categoria, especificações técnicas, materiais e ratings) transformados em uma representação textual canônica e convertidos em um vetor semântico de 768 dimensões, persistido no produto com transição atômica para `"vectorized"`, para que o catálogo fique pronto para busca semântica no motor de recomendação.

**Why this priority**: Sem a conversão dos dados consolidados em vetores padronizados e a transição de status para `"vectorized"`, nenhum tênis pode ser recuperado pelas consultas de recomendação semântica.

**Independent Test**: Pode ser testada submetendo tênis em `"data fully collected"` com especificações e ratings válidos, verificando que o vetor gerado possui exatamente 768 dimensões finitas, é salvo no registro do tênis e o status transiciona atomicamente para `"vectorized"`, enquanto reexecuções sobre tênis já `"vectorized"` não geram reprocessamento.

**Acceptance Scenarios**:

1. **Given** um tênis em status `"data fully collected"` com especificações técnicas e ratings válidos, **When** a Etapa 5 processa o registro, **Then** gera um texto canônico consolidado, obtém o vetor de 768 dimensões via provedor de embeddings, valida sua dimensionalidade e finitude, persiste o vetor no tênis e atualiza seu status para `"vectorized"`.
2. **Given** um tênis já em status `"vectorized"` com vetor de 768 dimensões válido, **When** o processo da Etapa 5 executa novamente sobre o catálogo, **Then** o tênis é ignorado sem nova chamada ao provedor de embeddings nem sobrescrita desnecessária.
3. **Given** uma resposta inválida do provedor de embeddings (ex.: dimensionalidade diferente de 768, vetor vazio ou valores não finitos), **When** a validação pós-geração executa, **Then** o vetor inválido é rejeitado integralmente sem persistir vetor parcial e sem transicionar o tênis para `"vectorized"`.

---

### User Story 2 - Indexação Idempotente do Glossário de Tecnologias (Priority: P1)

Como operador da plataforma, quero manter e vetorizar o glossário técnico de tecnologias e atributos de calçados (`technology_glossary`) cobrindo materiais, conforto, amortecimento, aderência (grip), peso e durabilidade com vetores de 768 dimensões, utilizando chave canônica única, para enriquecer a recuperação semântica com conhecimento técnico padronizado sem duplicar entradas em reexecuções.

**Why this priority**: O PRD estabelece o glossário de tecnologias vetorizado como peça central da base RAG para conectar descrições em linguagem natural dos usuários às tecnologias reais dos calçados.

**Independent Test**: Pode ser testada executando a rotina de sincronização/vetorização do glossário duas vezes consecutivas com o mesmo conjunto de tecnologias, verificando que todos os itens recebem vetores de 768 dimensões e que a contagem total de documentos na coleção permanece idêntica após a segunda execução.

**Acceptance Scenarios**:

1. **Given** entradas técnicas do glossário cobrindo os domínios de materiais, amortecimento, aderência, conforto, peso e durabilidade, **When** o processo de vetorização do glossário executa, **Then** cada entrada é vetorizada em 768 dimensões e persistida por *upsert* idempotente usando sua chave canônica única.
2. **Given** entradas do glossário já vetorizadas e inalteradas no banco, **When** a sincronização executa novamente, **Then** nenhuma entrada duplicada é criada e entradas inalteradas convergem sem reprocessamento redundante.

---

### User Story 3 - Escalabilidade Concorrente, Recuperação de Falhas e Prontidão Vetorial (Priority: P2)

Como mantenedor do sistema, quero que o processamento de vetorização execute em *worker pool* concorrente com reivindicação atômica por *lease* expirável, controle limitado de retentativas em falhas transitórias, cancelamento gracioso via contexto, emissão de eventos estruturados e definição verificável dos índices vetoriais (`cosine`, `768` dimensões), para escalar lotes grandes com segurança e observabilidade em tempo real.

**Why this priority**: Garante que múltiplos workers não vetorizem o mesmo tênis simultaneamente, que falhas externas não travem o lote indefinidamente e que o dashboard em tempo real acompanhe cada transição.

**Independent Test**: Pode ser testada executando múltiplos workers concorrentes sobre um lote de tênis em `"data fully collected"`, simulando falha transitória do provedor de embeddings e cancelamento por contexto, confirmando reivindicação única, respeito ao limite de retentativas, preservação de estado em cancelamento e emissão de eventos estruturados.

**Acceptance Scenarios**:

1. **Given** múltiplos workers concorrentes consumindo o mesmo lote em `"data fully collected"`, **When** todos reivindicam trabalho simultaneamente, **Then** cada tênis é reivindicado atomicamente por no máximo um worker.
2. **Given** uma falha no provedor de embeddings dentro do limite máximo configurado de tentativas (`MaxRetries = 3`), **When** o tratamento de erro executa, **Then** o tênis retorna ao estado elegível (`"data fully collected"`) com registro do erro e incremento de tentativa, ou é marcado como `"vectorization_failed"` ao atingir o limite máximo, emitindo evento estruturado.
3. **Given** interrupção abrupta de um worker durante a vetorização, **When** o tempo de *lease* configurado expira, **Then** outro worker pode reivindicar e concluir a vetorização do tênis automaticamente.

---

### Edge Cases

- O que acontece quando não existem tênis em `"data fully collected"`? O worker pool DEVE encerrar de forma limpa com zero erros e zero chamadas ao provedor de embeddings.
- O que acontece quando um tênis em `"data fully collected"` possui campos textuais opcionais vazios (ex.: `lining` ausente), mas possui nome, categoria/marca, especificações técnicas principais e ratings? O construtor de texto canônico DEVE montar uma representação limpa omitindo campos vazios sem falhar, gerando o vetor normalmente.
- O que acontece quando o provedor de embeddings retorna erro de cota/rede ou cancelamento de contexto no meio de um lote? O worker DEVE interromper novas reivindicações ao detectar contexto cancelado e reverter o registro em andamento sem corromper o vetor ou marcar `"vectorized"`.
- O que acontece quando o ambiente de banco não suporta criação automática de índice Atlas Search (ex.: MongoDB local em testes)? A verificação/aplicação de definição de índice vetorial DEVE ser isolada ou tolerar ausência de Atlas Search sem quebrar a persistência documental nem a suíte de testes unitários.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O sistema DEVE definir um contrato desacoplado de provedor de embeddings capaz de gerar vetores numéricos a partir de textos estruturados, sem acoplamento direto dos workers ou domínio ao SDK do provedor.
- **FR-002**: O sistema DEVE construir de forma determinística uma representação textual canônica do tênis consolidado (incluindo nome, marca, categoria, dimensões relevantes, tecnologia de amortecimento, padrão de solado, materiais por parte e perfil de ratings) para alimentação do provedor de embeddings.
- **FR-003**: O sistema DEVE validar estritamente todo vetor retornado antes da persistência, exigindo exatamente `768` dimensões e todos os valores finitos (rejeitando vetores vazios, `NaN` ou infinitos).
- **FR-004**: O sistema DEVE reivindicar atomicamente tênis elegíveis em status `"data fully collected"` (ou em `"vectorizing"` com *lease* expirado), impedindo processamento concorrente duplicado do mesmo registro.
- **FR-005**: Em caso de aprovação da validação do vetor, o sistema DEVE persistir o embedding no documento do tênis, atualizar o carimbo de atualização e transicionar atomicamente o status para `"vectorized"`.
- **FR-006**: Em caso de falha na geração ou validação do vetor, o sistema NÃO DEVE persistir vetor parcial e DEVE registrar a tentativa e o motivo do erro, retornando o tênis para `"data fully collected"` até o limite configurável de `3` tentativas ou marcando como `"vectorization_failed"` ao exceder o limite.
- **FR-007**: O sistema DEVE manter uma base curada e versionada do glossário de tecnologias (`technology_glossary`) e sincronizá-la de forma idempotente por chave canônica única, cobrindo materiais, amortecimento, aderência, conforto, peso e durabilidade com vetores de `768` dimensões.
- **FR-008**: O sistema DEVE fornecer definição verificável dos índices vetoriais para `shoe` e `technology_glossary` com métrica `cosine` e `768` dimensões, além de contrato de consulta por similaridade (`$vectorSearch`) pronto para consumo pela camada de recomendação.
- **FR-009**: O sistema DEVE executar a vetorização em *worker pool* concorrente com concorrência configurável, cancelamento gracioso via contexto e isolamento de falhas por item.
- **FR-010**: O sistema DEVE emitir eventos estruturados para início de vetorização, transição para `"vectorized"`, sincronização do glossário e falhas/retentativas, compatíveis com o canal de observabilidade em tempo real do pipeline.

### Key Entities

- **Tênis Vetorizado (Sneaker)**: Entidade do catálogo em `shoe` que recebe `embedding` (768 dimensões) e avança de `"data fully collected"` para `"vectorized"` (ou `"vectorization_failed"` ao exceder tentativas).
- **Entrada do Glossário de Tecnologias (TechnologyGlossaryEntry)**: Documento em `technology_glossary` identificado por chave canônica única (`slug`/`key`), nome da tecnologia/atributo, domínio técnico, descrição consolidada e vetor semântico de 768 dimensões.
- **Especificação de Índice Vetorial (VectorIndexDefinition)**: Metadados estruturados descrevendo coleção alvo, campo vetorial (`embedding`), `768` dimensões e métrica `cosine` para MongoDB Atlas Vector Search, acompanhados de plano de rollback.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% dos tênis persistidos no status `"vectorized"` possuem vetor válido com exatamente `768` dimensões finitas.
- **SC-002**: 100% das execuções concorrentes sobre o mesmo lote reivindicam cada tênis elegível no máximo 1 vez, e reexecuções sobre tênis já `"vectorized"` ou entradas inalteradas do glossário resultam em `0` reprocessamentos e `0` registros duplicados.
- **SC-003**: 100% das falhas na geração ou validação do vetor abortam sem gravar vetores parciais nem transicionar para `"vectorized"`, respeitando o limite máximo de `3` tentativas antes de marcar falha definitiva.
- **SC-004**: Toda transição para `"vectorized"` e toda falha/retentativa de vetorização emitem evento estruturado rastreável.

## Assumptions

- Os tênis elegíveis para a Etapa 5 encontram-se no status `"data fully collected"` produzidos pela Etapa 4 (`005-validation-rating-engine`), com `technical_specs` e `ratings` inteiros (`0–100`) já validados.
- O modelo de embeddings adotado utiliza dimensionalidade padrão de `768` dimensões e métrica `cosine`, conforme definido no PRD e na Constituição do projeto.
- O endpoint conversacional de Chat RAG (`POST /api/v1/chat`, Seção 3.4 do PRD) consumirá os vetores e consultas `$vectorSearch` produzidos por esta Etapa 5 em uma entrega subsequente focada na experiência conversacional.
