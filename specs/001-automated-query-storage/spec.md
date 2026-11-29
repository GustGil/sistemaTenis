# Feature Specification: Armazenamento Automatizado de Queries de Busca

**Feature Branch**: `001-automated-query-storage`

**Created**: 2026-11-28

**Status**: Draft

**Input**: User description: "crie uma especificação para o armazenamento de queries geradas pela inteligencia artifical para a consulta e armazene dentro do mongodb, de forma automatizada, cada querie deve referenciar a qual tenis esta relacionada"

## Clarifications

### Session 2026-11-28

- Q: Como as queries de busca geradas devem ser armazenadas em relação ao registro do tênis correspondente? → A: Apenas coleção dedicada (cada query é um documento próprio com referência obrigatória `sneaker_id` e estado de execução, sem duplicação no documento do tênis).
- Q: Quando novas queries forem geradas novamente para um mesmo tênis (ex.: após rollback ou reprocessamento), o que deve acontecer com as queries anteriores? → A: Marcar as queries anteriores como arquivadas/inativas e armazenar apenas as novas (preserva histórico sem reexecutar antigas).
- Q: Qual deve ser o escopo de acionamento desta feature para executar a geração e o armazenamento automatizado de queries? → A: Apenas serviço/worker automatizado da Etapa 2 (acionável via CLI/pipeline e reutilizável por futura API de controle).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Geração Automatizada e Armazenamento Vinculado de Queries (Priority: P1)

Como operador da plataforma, quero que o sistema gere automaticamente consultas de busca por meio de inteligência artificial para cada tênis pendente de enriquecimento e armazene cada query com uma referência explícita ao tênis correspondente, para que a etapa seguinte de coleta tenha termos prontos e rastreáveis sem intervenção manual.

**Why this priority**: Sem a geração automatizada e o vínculo persistente entre cada consulta de busca e o seu respectivo tênis, o pipeline de dados permanece travado na coleta inicial e não consegue avançar para a busca de especificações técnicas.

**Independent Test**: Pode ser testada integralmente mantendo um ou mais tênis no status `"pending"`, disparando o processo automatizado e verificando que um conjunto de queries válidas foi persistido — cada uma referenciando o identificador único do tênis — e que o status do tênis avançou para `"generated queries"`.

**Acceptance Scenarios**:

1. **Given** um tênis cadastrado em status `"pending"` com seus atributos básicos (nome, categoria, preço e link de origem), **When** o fluxo automatizado de geração e armazenamento de queries é executado, **Then** um conjunto estruturado de consultas de busca é gerado pela inteligência artificial, cada query é persistida com referência obrigatória ao identificador único desse tênis e o status do tênis é atualizado para `"generated queries"`.
2. **Given** múltiplos tênis em status `"pending"`, **When** o processamento automatizado em lote é executado, **Then** cada tênis recebe seu próprio conjunto de queries vinculadas e nenhuma query é associada ao tênis incorreto.
3. **Given** nenhum tênis em status `"pending"` no repositório, **When** o processamento automatizado é executado, **Then** o fluxo encerra de forma limpa sem criar novos registros nem reportar falhas.

---

### User Story 2 - Execução Idempotente e Deduplicação por Tênis (Priority: P2)

Como operador da plataforma, quero que reexecuções do processo automatizado sejam idempotentes e eliminem duplicidades por tênis, para que retentativas após falhas transitórias ou execuções sobrepostas não gerem queries repetidas nem corrompam o estado do catálogo.

**Why this priority**: Pipelines automatizados estão sujeitos a retentativas; sem idempotência e deduplicação por tênis, o armazenamento acumularia consultas redundantes e desperdiçaria cotas de busca na etapa seguinte.

**Independent Test**: Pode ser testada executando o processo múltiplas vezes para o mesmo tênis (ou simulando queries repetidas na resposta da IA) e verificando que a quantidade final de queries armazenadas para aquele tênis permanece íntegra e sem duplicatas.

**Acceptance Scenarios**:

1. **Given** um tênis que já possui queries armazenadas e status `"generated queries"`, **When** o processo automatizado em lote é executado novamente, **Then** esse tênis é ignorado e nenhuma query duplicada é persistida.
2. **Given** que a geração por inteligência artificial retorna duas ou mais queries equivalentes (diferindo apenas em espaços extras ou capitalização) para o mesmo tênis, **When** ocorre a validação e persistência, **Then** as queries são normalizadas e deduplicadas antes do armazenamento, mantendo apenas entradas únicas por tênis.

---

### User Story 3 - Consulta e Rastreabilidade de Queries por Tênis (Priority: P2)

Como processo consumidor (etapa de coleta) ou operador, quero recuperar todas as queries armazenadas para um tênis específico juntamente com seus metadados de ciclo de vida, para executar buscas web e auditar o andamento do pipeline por modelo.

**Why this priority**: Armazenar queries só gera valor quando etapas posteriores e ferramentas de monitoramento conseguem consultar diretamente todas as queries vinculadas a um tênis específico.

**Independent Test**: Pode ser testada consultando as queries armazenadas filtrando pelo identificador único de um tênis e confirmando que apenas as queries daquele tênis são retornadas, com data de criação e estado de execução.

**Acceptance Scenarios**:

1. **Given** queries armazenadas para múltiplos tênis distintos, **When** uma consulta é realizada informando o identificador único de um tênis, **Then** apenas as queries que referenciam aquele tênis são retornadas.
2. **Given** queries armazenadas para um tênis, **When** uma etapa posterior consulta os termos pendentes de execução, **Then** é possível distinguir quais queries já foram utilizadas na busca e quais ainda aguardam execução.

---

### User Story 4 - Validação Estrutural e Isolamento de Falhas (Priority: P3)

Como operador da plataforma, quero que respostas vazias, malformadas ou falhas na geração de queries sejam rejeitadas antes da persistência, para que dados parciais ou inválidos nunca sejam gravados e os tênis afetados permaneçam recuperáveis.

**Why this priority**: Provedores de inteligência artificial podem retornar respostas incompletas ou falhar temporariamente; isolar o erro preserva a integridade dos dados e permite reprocessamento seguro.

**Independent Test**: Pode ser testada simulando uma resposta vazia, inválida ou erro do provedor para um tênis `"pending"` e confirmando que zero queries são gravadas, o status permanece `"pending"` e o restante do lote continua sendo processado.

**Acceptance Scenarios**:

1. **Given** um tênis `"pending"` cuja geração retorna lista vazia ou formato inválido, **When** a validação pré-persistência é executada, **Then** nenhuma query é armazenada para esse tênis, seu status permanece `"pending"` e um evento estruturado de falha é registrado.
2. **Given** um lote com múltiplos tênis `"pending"` onde um deles falha na geração, **When** o lote é processado, **Then** a falha fica isolada ao tênis com erro e os demais tênis válidos do lote avançam normalmente para `"generated queries"`.

---

### Edge Cases

- O que acontece quando um tênis `"pending"` possui atributos opcionais ausentes (como preço ou categoria)? O sistema DEVE gerar queries com os atributos obrigatórios disponíveis (nome e contexto disponível) ou rejeitar com erro claro caso o nome do tênis esteja vazio.
- O que acontece quando o processo é interrompido no meio de um lote? Tênis ainda não concluídos DEVEM permanecer em `"pending"`, sem gravação parcial marcada como `"generated queries"`.
- O que acontece quando duas execuções concorrentes tentam processar o mesmo tênis `"pending"`? Garantias atômicas de unicidade e transição de estado DEVEM impedir gravação duplicada de queries para o mesmo tênis.
- O que acontece quando a IA retorna strings vazias ou com espaços excedentes na lista de queries? Entradas vazias após limpeza de espaços DEVEM ser descartadas antes da validação final e persistência.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O sistema DEVE identificar automaticamente todos os tênis no repositório que estejam com status `"pending"` aguardando geração de queries.
- **FR-002**: O sistema DEVE acionar a geração automatizada de consultas de busca por inteligência artificial utilizando os atributos básicos de cada tênis pendente (nome, categoria e contexto do modelo).
- **FR-003**: O sistema DEVE validar estritamente a estrutura da resposta gerada antes de qualquer gravação, rejeitando listas vazias ou formatos inválidos sem persistir dados parciais.
- **FR-004**: O sistema DEVE armazenar cada query gerada exclusivamente como um registro independente em uma coleção dedicada, contendo referência obrigatória ao identificador único do tênis (`sneaker_id`), sem espelhar o array de queries dentro do documento do tênis.
- **FR-005**: O sistema DEVE normalizar e deduplicar queries por tênis antes e durante a persistência, garantindo idempotência em reexecuções sem criar registros duplicados para o mesmo tênis.
- **FR-006**: O sistema DEVE registrar metadados operacionais em cada query armazenada, incluindo data/hora de criação, data/hora de atualização e estado de ciclo de vida na coleta (`pending_search`, `executed`, `archived`). Em caso de regeneração para um mesmo tênis (ex.: após rollback), as queries anteriores DEVEM ser marcadas como `archived` antes da ativação das novas.
- **FR-007**: O sistema DEVE atualizar atomicamente o status do tênis de `"pending"` para `"generated queries"` somente após a persistência bem-sucedida de seu conjunto válido de queries.
- **FR-008**: O sistema DEVE permitir a recuperação eficiente de todas as queries associadas a um determinado identificador de tênis, bem como a filtragem pelo estado de execução da query.
- **FR-009**: O sistema DEVE isolar falhas por tênis durante execuções em lote, mantendo o tênis com falha no status `"pending"` sem interromper o processamento dos demais itens.
- **FR-010**: O sistema DEVE emitir eventos/logs estruturados para cada transição de status (`pending` → `generated queries`) e para cada falha ou rollback ocorrido durante o processo.

### Key Entities

- **Tênis (Sneaker)**: Entidade do catálogo que representa um calçado esportivo coletado inicialmente, contendo identificador único, nome, categoria, preço, URL canônica e status no ciclo de vida (`pending`, `generated queries`, etc.).
- **Query de Busca (Search Query)**: Entidade persistente que representa uma consulta individual gerada por inteligência artificial para pesquisa web. Contém identificador único, referência obrigatória ao Tênis de origem (`sneaker_id`), texto normalizado da consulta, estado de execução na coleta e timestamps de criação/atualização.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% das queries armazenadas possuem uma referência válida e não nula para um tênis existente no catálogo.
- **SC-002**: Reexecuções do fluxo automatizado sobre tênis já processados ou com respostas repetidas resultam em 0 registros de queries duplicados por tênis.
- **SC-003**: 100% dos tênis que sofrerem falha de validação ou erro do provedor de IA permanecem em status `"pending"` com 0 queries parciais persistidas.
- **SC-004**: O processo automatizado converte um lote de tênis `"pending"` para `"generated queries"` sem intervenção manual, permitindo consulta imediata de todas as queries vinculadas a qualquer tênis pelo seu identificador.

## Assumptions

- Os tênis em status `"pending"` já foram previamente coletados e persistidos pela etapa inicial de coleta (Etapa 1 do PRD).
- Cada tênis recebe um conjunto-alvo de aproximadamente 15 consultas distintas (alinhado ao template de prompt existente), sendo aceito qualquer conjunto não vazio que passe na validação estrutural.
- Armazenar cada query exclusivamente como documento próprio em coleção dedicada com referência ao tênis (`sneaker_id`) atende diretamente ao requisito de rastreabilidade por query, evita escrita dupla e permite controle granular de execução na Etapa 3 (Collector).
- O escopo desta entrega limita-se ao serviço/worker automatizado da Etapa 2 (acionável via CLI/pipeline e reutilizável por futura camada HTTP), ficando os endpoints REST `start`/`stop` e o streaming SSE para entrega dedicada de orquestração/dashboard.
- A execução automatizada respeita as restrições da Constituição do projeto quanto ao desacoplamento do provedor de IA, uso de saídas estruturadas (JSON Schema), idempotência e observabilidade em tempo real.
