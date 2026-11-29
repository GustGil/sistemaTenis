# Feature Specification: Dashboard de Controle e Tabelas por Estado do Pipeline

**Feature Branch**: `007-pipeline-control-dashboard`  
**Created**: 2026-11-28  
**Status**: Draft  
**Input**: User description: "especifique de acorco com a seção 3.3 do docs/PRD.md, gostaria de possuir tabelas, a tela possui uma tabela para cada estado, sendo possivel controlar se o tenis em questão, tendo opções de parar o processo de um tenis em especifico, para o processo completo, e voltar o processo"

## Clarifications

### Session 2026-11-28

- Q: Como as tabelas de estado devem ser organizadas na tela do dashboard? → A: Exibir 6 tabelas na tela: os 5 estágios principais do PRD (`pending`, `generated queries`, `collecting`, `data fully collected`, `vectorized`) + 1 tabela **Falhas** (`*_failed`), exibindo estados intermediários (`data_extracted`, `validating`, `vectorizing`) como badge na tabela do estágio correspondente.
- Q: Ao acionar "Voltar processo" em um tênis específico, como deve funcionar a escolha do estado de destino? → A: Seletor com os estágios anteriores válidos, tendo o estágio imediatamente anterior como padrão rápido.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Tabelas por Estado com Movimentação em Tempo Real (Priority: P1)

Como operador/administrador da plataforma, quero visualizar na tela uma tabela dedicada para cada estado do pipeline (`pending`, `generated queries`, `collecting`, `data fully collected`, `vectorized` e estados intermediários/de falha), onde cada tênis sai automaticamente da tabela do estado anterior e entra na tabela do novo estado em tempo real assim que seu processamento avança ou sofre *rollback*, para acompanhar com precisão o andamento de todo o catálogo sem recarregar a página.

**Why this priority**: A visibilidade segmentada por estado em tabelas vivas é a base operacional do dashboard descrito na Seção 3.3 do PRD; sem ela o operador não consegue enxergar gargalos nem localizar tênis específicos para controle.

**Independent Test**: Pode ser testada abrindo o dashboard com tênis distribuídos em diferentes estados e disparando transições de estado (avanço e *rollback*), verificando que cada tênis aparece na tabela correspondente ao seu estado atual, sai imediatamente da tabela anterior ao transicionar e exibe informações essenciais (nome, marca/categoria, tentativas, último erro e ações disponíveis).

**Acceptance Scenarios**:

1. **Given** tênis cadastrados em diferentes estados no banco (`pending`, `generated queries`, `collecting`, `data fully collected`, `vectorized`), **When** o administrador acessa a tela do dashboard de pipeline, **Then** o sistema exibe uma tabela para cada estado com a contagem e os registros correspondentes ao estado atual de cada tênis.
2. **Given** um tênis exibido na tabela do estado `"pending"`, **When** o pipeline processa esse tênis e ele transiciona para `"generated queries"` (e posteriormente para `"collecting"`, `"data fully collected"` e `"vectorized"`), **Then** o evento em tempo real remove o tênis da tabela anterior e o insere na tabela do novo estado sem duplicá-lo e sem necessidade de atualizar a página.
3. **Given** um evento de *rollback* ou falha ocorrido durante qualquer etapa, **When** o evento é emitido em tempo real, **Then** o tênis move-se para a tabela do estado de destino do *rollback* (ou de falha) exibindo o motivo registrado e o histórico recente de eventos.

---

### User Story 2 - Controle Granular por Tênis: Parar e Voltar Processo (Priority: P1)

Como operador/administrador, quero ter ações diretamente na linha de cada tênis dentro de sua tabela para **parar o processo daquele tênis específico** (pausando seu avanço automático sem interromper os demais) ou **voltar o processo daquele tênis** para uma etapa anterior, para corrigir ou reprocessar modelos problemáticos sem afetar o restante do catálogo.

**Why this priority**: O controle individual por produto (parar um tênis específico e voltar o processo de um tênis específico) é requisito central solicitado para operação segura do pipeline em produção.

**Independent Test**: Pode ser testada acionando a ação de parar em um tênis específico enquanto o pipeline global continua rodando e acionando a ação de voltar em um tênis em estágio avançado, verificando que o tênis parado não é reivindicado pelos workers seguintes, o tênis revertido move para a tabela do estado anterior escolhido e todas as ações são idempotentes e refletidas em tempo real.

**Acceptance Scenarios**:

1. **Given** um tênis em qualquer estado ativo ou aguardando processamento na sua tabela, **When** o administrador aciona **"Parar processo"** para esse tênis específico, **Then** o tênis é marcado como pausado para processamento (interrompendo seu avanço para novas etapas sem parar os demais tênis do pipeline), permanece visível com indicador de pausado (e opção de retomar) e emite evento estruturado em tempo real.
2. **Given** um tênis em um estágio avançado (ex.: `"vectorized"`, `"data fully collected"`, `"collecting"` ou `"generated queries"`), **When** o administrador aciona **"Voltar processo"** selecionando o estado anterior de destino (ou o passo imediatamente anterior), **Then** o sistema executa o *rollback* controlado daquele tênis para o estado anterior desejado, remove-o da tabela atual, move-o para a tabela do estado de destino e registra o motivo/evento de *rollback* em tempo real.
3. **Given** duas requisições consecutivas para parar ou voltar o mesmo tênis para o mesmo estado, **When** ambas são processadas pelo backend, **Then** a operação é idempotente sem corromper dados nem gerar eventos duplicados inconsistentes.

---

### User Story 3 - Controle Global do Pipeline: Iniciar e Parar Processo Completo (Priority: P2)

Como operador/administrador, quero iniciar e parar o processamento completo do pipeline (encadeando as etapas de coleta, geração de queries, extração, validação/rating e vetorização) a partir do cabeçalho do dashboard, com cancelamento gracioso em andamento e proteção de acesso administrativo, para controlar o consumo de recursos e operar todo o fluxo em um único painel.

**Why this priority**: Complementa o controle granular por tênis com o botão de emergência e operação global exigido na Seção 3.3 do PRD.

**Independent Test**: Pode ser testada acionando o início e a parada global do pipeline no dashboard, confirmando que o estado global (`running`/`idle`/`stopping`) atualiza em tempo real, que workers em execução respeitam o cancelamento gracioso e que usuários não administradores recebem acesso negado.

**Acceptance Scenarios**:

1. **Given** o pipeline global ocioso e um administrador autenticado no dashboard, **When** o administrador aciona **"Iniciar processo completo"**, **Then** o pipeline inicia de forma idempotente executando as etapas pendentes em sequência/concorrência e atualizando as tabelas em tempo real conforme cada tênis avança.
2. **Given** o pipeline global em execução, **When** o administrador aciona **"Parar processo completo"**, **Then** o sistema propaga o cancelamento gracioso para todas as etapas em andamento, interrompe novas reivindicações de tênis e atualiza o status global para ocioso após encerrar as tarefas ativas.
3. **Given** um usuário não autenticado ou sem perfil `admin`, **When** tenta acessar as tabelas de controle ou acionar comandos globais/por tênis, **Then** o acesso é negado.

---

### Edge Cases

- O que acontece quando o administrador solicita **"Parar processo"** para um tênis que está exatamente em execução naquele segundo (`collecting`, `validating` ou `vectorizing`)? O tênis deve ser marcado como pausado imediatamente; se o worker concluir a etapa corrente ou for cancelado, ele não pode transicionar automaticamente para a próxima etapa enquanto permanecer pausado.
- O que acontece quando o administrador solicita **"Voltar processo"** para um tênis em `"pending"` (primeiro estado)? A ação deve estar desabilitada na interface e rejeitada com erro claro no backend, pois não há etapa anterior a `"pending"`.
- O que acontece quando uma tabela de determinado estado não possui nenhum tênis no momento? A tabela deve continuar visível na tela (preservando o mapa completo de estados do pipeline) com estado vazio claro ("Nenhum tênis neste estado") e contagem `0`.
- O que acontece se a conexão de streaming em tempo real (SSE) cair temporariamente? A interface deve exibir indicador de reconexão e ressincronizar o snapshot completo das tabelas ao reconectar para evitar divergência visual.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O sistema DEVE expor um endpoint de consulta do estado atual do catálogo agrupado/listável por estado do pipeline (incluindo flag de pausa individual, contagem de tentativas, último erro e timestamp de atualização) para popular as tabelas iniciais do dashboard.
- **FR-002**: O frontend DEVE renderizar na tela do dashboard de pipeline **6 tabelas**: os 5 estágios principais do PRD (`pending`, `generated queries`, `collecting`, `data fully collected`, `vectorized`) + 1 tabela **Falhas** (`collection_failed`, `validation_failed`, `vectorization_failed`), exibindo contagem de itens, badge para subestados intermediários (`data_extracted`, `validating` na tabela `collecting`/`data fully collected` e `vectorizing` na tabela `data fully collected`/`vectorized`) e lista de tênis pertencentes exclusivamente àquele grupo.
- **FR-003**: Sempre que um evento em tempo real indicar mudança de estado de um tênis (avanço, *rollback*, pausa ou retomada), a interface DEVE remover o tênis da tabela de origem e movê-lo imediatamente para a tabela de destino correspondente (atualizando as contagens de ambas as tabelas).
- **FR-004**: O sistema DEVE permitir **parar/pausar o processo de um tênis específico** (e posteriormente retomá-lo), impedindo de forma atômica que workers das Etapas 2, 3, 4 ou 5 reivindiquem tênis marcados como pausados.
- **FR-005**: O sistema DEVE permitir **voltar o processo (*rollback* manual) de um tênis específico** através de um seletor com os estágios anteriores válidos (tendo o estágio imediatamente anterior como padrão rápido: `vectorized` → `data fully collected` / `generated queries` / `pending`; `data fully collected` → `generated queries` / `pending`; `data_extracted` → `generated queries` / `pending`; `generated queries` → `pending`; estados `*_failed` → estado de recuperação correspondente), limpando/invalidando artefatos inconsistentes da etapa revertida quando necessário e mantendo a operação idempotente.
- **FR-006**: O sistema DEVE permitir **iniciar e parar o processo completo do pipeline** globalmente de forma idempotente, encadeando as Etapas 2, 3, 4 e 5 sob um contexto cancelável com cancelamento gracioso.
- **FR-007**: Toda transição de estado, parada global, parada/retomada individual e *rollback* manual DEVE emitir evento estruturado em tempo real via Server-Sent Events (SSE) para atualização imediata das tabelas e do log de auditoria/eventos na tela.
- **FR-008**: Todos os endpoints e a visualização administrativa do dashboard de controle DEVEM ser protegidos por autenticação JWT em cookie `HttpOnly` e autorização `admin` (RBAC).

### Key Entities

- **Estado de Controle do Tênis (Pipeline Control State)**: Visão operacional de um tênis nas tabelas do dashboard contendo identificador, nome, marca, categoria, `status` atual, indicador `paused` (`bool`), `paused_reason`/`paused_at`, contadores de tentativas, último erro e timestamp de atualização.
- **Evento de Pipeline em Tempo Real (PipelineEvent)**: Mensagem transmitida via SSE contendo estágio, `sneaker_id`, estado anterior/novo (ou ação de pausa/retomada/rollback), mensagem de erro/motivo e carimbo de tempo.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% das transições de estado (avanço ou *rollback*) refletem-se nas tabelas da tela em tempo real, movendo o tênis da tabela de origem para a tabela de destino sem duplicidade de linhas e sem recarregamento manual da página.
- **SC-002**: 100% dos tênis marcados com **"Parar processo"** permanecem bloqueados para reivindicação automática pelos workers em todas as etapas até serem explicitamente retomados.
- **SC-003**: 100% das ações de **"Voltar processo"** convergem de forma idempotente para o estado anterior solicitado sem corromper o catálogo, emitindo evento rastreável no canal SSE.
- **SC-004**: O comando global **"Parar processo completo"** interrompe novas reivindicações imediatamente e encerra com segurança os workers em andamento sem perda de consistência dos registros.

## Assumptions

- Os estados exibidos em tabelas na tela seguem o ciclo de vida já implementado nas Etapas 1–5 (`pending`, `generated queries`, `collecting`, `data_extracted`, `validating`, `data fully collected`, `vectorizing`, `vectorized`) mais uma tabela agrupada ou dedicada para falhas (`collection_failed`, `validation_failed`, `vectorization_failed`) para que nenhum tênis fique invisível ao operador.
- A autenticação e autorização de administrador (`RequireAdmin` + cookie JWT `HttpOnly`) já implementadas no backend (`internal/auth`, `internal/api/middleware`) serão reutilizadas integralmente.
- O frontend será construído no projeto existente em `web/SistemaTenis/` utilizando React.js e TailwindCSS conforme o PRD e a Constituição.
