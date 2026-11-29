# Feature Specification: API Backend REST, Autenticação e Controle do Pipeline

**Feature Branch**: `003-backend-rest-api`

**Created**: 2026-11-28

**Status**: Draft

**Input**: User description: "leia @docs/PRD.md, vmoas começar a api backend, especifique focando em um codigo idepotente, com qualidae e que não possua erros arquiteturais"

## Clarifications

### Session 2026-11-28

- Q: Quem deve ter permissão para executar rotas administrativas de escrita no catálogo e de controle do pipeline? → A: RBAC estrito: apenas usuários com `role = "admin"` podem executar escrita em tênis e controle/eventos do pipeline; `user` (padrão no registro) acessa rotas públicas e consulta do próprio perfil.
- Q: Ao enviar uma requisição `POST` para cadastrar um tênis cuja URL canônica já existe no catálogo, qual deve ser a resposta da API? → A: Sucesso idempotente (`201 Created` quando novo; `200 OK` retornando o registro existente quando a URL canônica já estiver cadastrada).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Autenticação Segura de Usuários e Gestão de Sessão (Priority: P1)

Como usuário da plataforma, quero realizar cadastro, login, verificação de sessão ativa e logout com proteção de credenciais e sessão baseada em cookie seguro, para acessar funcionalidades personalizadas e administrativas com proteção contra acesso não autorizado.

**Why this priority**: A proteção de rotas administrativas e personalizadas é pré-requisito de segurança para expor operações de escrita e controle do pipeline na web.

**Independent Test**: Pode ser testada registrando um usuário, efetuando login, acessando uma rota protegida com a sessão ativa, repetindo o logout e confirmando que rotas protegidas passam a rejeitar requisições sem sessão válida.

**Acceptance Scenarios**:

1. **Given** dados válidos de cadastro (nome, e-mail único e senha atendendo ao mínimo de segurança), **When** o usuário solicita o registro, **Then** a conta é criada com senha protegida por hash irreversível e sem expor o segredo na resposta; tentativas repetidas com o mesmo e-mail são rejeitadas de forma determinística.
2. **Given** um usuário cadastrado com credenciais válidas, **When** realiza login, **Then** uma sessão autenticada é emitida em cookie seguro (`HttpOnly`, `Secure`, `SameSite=Lax`) sem expor o token no corpo de resposta.
3. **Given** uma requisição a recurso protegido sem cookie de sessão válido ou expirado, **When** a requisição chega à API, **Then** o acesso é negado imediatamente com resposta padronizada de não autorizado.
4. **Given** uma sessão autenticada ou já encerrada, **When** o usuário aciona o logout, **Then** o cookie de sessão é invalidado de forma idempotente sem erro em chamadas repetidas.

---

### User Story 2 - Catálogo, Busca Filtrada, CRUD Idempotente e Comparador de Tênis (Priority: P1)

Como usuário ou operador da plataforma, quero consultar tênis com filtros combinados e paginação, comparar dois ou mais modelos lado a lado, e executar operações de criação, atualização e remoção (`DELETE`) de forma idempotente, para consumir e manter o catálogo de forma confiável.

**Why this priority**: É o núcleo de negócio da API Web (PRD Seção 3.4 e Fase 2), entregando valor imediato tanto para consulta pública/comparação quanto para administração do catálogo já coletado.

**Independent Test**: Pode ser testada criando/atualizando registros, listando com filtros combinados (categoria/marca, preço, ratings `0–100`), comparando 2+ IDs e removendo um registro via `DELETE`, verificando respostas padronizadas e integridade dos dados.

**Acceptance Scenarios**:

1. **Given** múltiplos tênis persistidos no catálogo, **When** uma consulta é feita com filtros combinados (marca/categoria, faixa de preço e pontuação mínima `0–100` por atributo) e paginação, **Then** apenas os itens compatíveis são retornados com metadados de paginação consistentes.
2. **Given** dois ou mais identificadores válidos de tênis, **When** o comparador é consultado, **Then** os modelos são retornados lado a lado destacando a pontuação de cada atributo e o modelo vencedor em cada quesito.
3. **Given** uma operação administrativa autenticada de criação idempotente, atualização ou remoção (`DELETE`) por identificador, **When** a operação é executada com payload validado, **Then** o recurso é persistido/atualizado/removido (incluindo limpeza de referências vinculadas no `DELETE`) ou retorna erro explícito padronizado caso inválido ou inexistente.

---

### User Story 3 - Controle Idempotente do Pipeline e Streaming em Tempo Real (Priority: P2)

Como operador autenticado, quero iniciar e parar o processamento do pipeline via comandos operacionais idempotentes e acompanhar transições de estado e falhas em tempo real, para gerenciar a coleta e geração de queries com visibilidade completa sem gerar workers duplicados.

**Why this priority**: Conecta os pipelines das Etapas 1 e 2 já construídos a um controle operacional seguro e observável em tempo real.

**Independent Test**: Pode ser testada autenticando como operador, assinando o fluxo de eventos em tempo real, enviando `start` duas vezes seguidas (verificando que não duplica execução), enviando `stop` duas vezes seguidas e observando os eventos de transição emitidos.

**Acceptance Scenarios**:

1. **Given** o pipeline parado, **When** um operador autenticado envia o comando `start`, **Then** o processamento inicia em segundo plano com controle seguro de ciclo de vida e emite eventos estruturados em tempo real.
2. **Given** o pipeline já em execução, **When** o operador envia novamente `start`, **Then** o sistema responde de forma idempotente mantendo apenas a execução ativa existente sem iniciar workers concorrentes duplicados.
3. **Given** o pipeline em execução ou já parado, **When** o operador envia `stop`, **Then** o cancelamento gracioso é acionado (ou confirmado se já parado) de forma idempotente e o estado atualizado é refletido nos eventos em tempo real.

---

### User Story 4 - Guias de Cuidados e Saúde da API (Priority: P3)

Como usuário ou monitor de infraestrutura, quero consultar guias estruturados de cuidados com tênis segmentados por material e verificar a saúde da API e de suas dependências, para orientar a conservação dos calçados e monitorar a disponibilidade do serviço.

**Why this priority**: Completa o módulo de conteúdo estático estruturado do PRD e fornece sinalização operacional essencial para execução em containers.

**Independent Test**: Pode ser testada consultando a listagem/filtro de guias de cuidado por material e o endpoint de healthcheck, validando resposta estruturada e status de saúde.

**Acceptance Scenarios**:

1. **Given** guias de cuidados cadastrados por tipo de material (cabedal/solado), **When** o usuário consulta os guias (com ou sem filtro por material), **Then** recebe as instruções estruturadas e recomendações associadas.
2. **Given** a API em execução, **When** o endpoint de verificação de saúde é consultado, **Then** retorna o estado de prontidão do serviço e da conexão com o repositório de dados.

---

### Edge Cases

- O que acontece quando uma requisição envia JSON malformado, campos desconhecidos ou valores de rating fora da faixa `0–100`? A API DEVE rejeitar na borda (binding/validação) com erro estruturado antes de acionar regras de negócio ou persistência.
- O que acontece quando um identificador de produto malformado é informado na URL? A API DEVE responder imediatamente com erro de requisição inválida, sem consultar o banco de dados.
- O que acontece quando o comparador recebe menos de 2 IDs, IDs duplicados ou algum ID inexistente? Deve rejeitar com erro claro quando houver menos de 2 modelos distintos ou quando algum modelo não for encontrado.
- O que acontece quando um cliente desconecta do canal de streaming em tempo real? O servidor DEVE limpar a assinatura do cliente sem vazar recursos nem interromper o pipeline.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O sistema DEVE expor endpoints de autenticação para cadastro, login, consulta do usuário autenticado e logout, armazenando senhas com hash criptográfico forte e emitindo sessão em cookie `HttpOnly`, `Secure` e `SameSite=Lax`.
- **FR-002**: Todas as rotas administrativas de escrita (`CREATE`, `UPDATE`, `DELETE`) e de controle do pipeline (`start`, `stop`, stream de eventos) DEVEM exigir sessão autenticada válida com papel `admin`, rejeitando acessos não autenticados (`401`) ou sem permissão (`403`). O registro padrão cria usuários com papel `user`.
- **FR-003**: O sistema DEVE validar e fazer binding estrito de todos os payloads e parâmetros de entrada na borda da API, retornando respostas de erro padronizadas sem vazar detalhes internos sensíveis.
- **FR-004**: O sistema DEVE disponibilizar listagem paginada de tênis com filtros combinados por categoria/marca, faixa de preço e pontuação mínima inteira (`0–100`) por atributo técnico, além de busca detalhada por ID.
- **FR-005**: O sistema DEVE disponibilizar endpoint de comparação para dois ou mais IDs distintos de tênis, retornando os atributos lado a lado e indicando o melhor modelo por quesito avaliado.
- **FR-006**: O sistema DEVE expor operações idempotentes de criação (`201` quando inédito, `200` com registro existente se a URL canônica já estiver cadastrada), atualização e remoção (`DELETE`) de tênis, reutilizando o repositório existente e garantindo limpeza de queries vinculadas na remoção.
- **FR-007**: O sistema DEVE expor comandos operacionais idempotentes (`start` e `stop`) para o pipeline e um canal de streaming em tempo real emitindo logs estruturados de transições de estado e falhas, com cancelamento gracioso no encerramento da aplicação.
- **FR-008**: O sistema DEVE disponibilizar endpoints de leitura de guias de cuidados segmentados por material e um endpoint de healthcheck verificando a disponibilidade do serviço e da persistência.
- **FR-009**: A arquitetura interna da API DEVE separar estritamente camadas de transporte (handlers/middlewares), regras de negócio (services) e acesso a dados (repositories), sem estado global mutável para controle de concorrência do pipeline ou sessões.

### Key Entities

- **Usuário (User)**: Representa uma conta cadastrada com identificador único, nome, e-mail único normalizado, hash de senha, papel/permissão e timestamps.
- **Tênis (Sneaker)**: Entidade do catálogo reutilizada das etapas anteriores, com suporte adicional a filtros por atributos, faixa de preço e comparações por pontuações inteiras (`0–100`).
- **Guia de Cuidados (Care Guide)**: Conteúdo estruturado de lavagem e conservação segmentado por material (cabedal/solado), instruções e referências recomendadas.
- **Estado de Execução do Pipeline (Pipeline Run State)**: Estado controlado em memória/contexto com garantia de exclusividade mútua para execução única idempotente e emissão de eventos estruturados.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% das rotas protegidas rejeitam requisições sem cookie de sessão válido (`401`), e 100% das rotas administrativas rejeitam usuários sem papel `admin` (`403`) com resposta de erro padronizada.
- **SC-002**: Chamadas repetidas consecutivas a `start`, `stop`, `logout` e gravação idempotente de tênis mantêm estado íntegro com 0 workers duplicados ou documentos duplicados.
- **SC-003**: 100% das entradas inválidas (JSON malformado, IDs inválidos, ratings fora de `0–100`) são rejeitadas na borda da API antes de atingir a camada de persistência.
- **SC-004**: Toda transição de estado do pipeline é entregue aos assinantes do canal em tempo real e registrada em log estruturado, sem vazamento de assinantes após desconexão.

## Assumptions

- Esta especificação cobre a fundação da API Web (Fase 2 do PRD + controles em tempo real e guias de cuidado), reutilizando os pacotes `internal/product`, `internal/queryStorage`, `internal/queryGenerator`, `internal/crawler` e `internal/scraper` já implementados.
- O endpoint conversacional de recomendação RAG (Chat IA com `$vectorSearch`) depende da Etapa 4/5 (glossário de tecnologias e vetorização de `768` dimensões) e será especificado em entrega dedicada após a vetorização.
- Em desenvolvimento local sobre HTTP simples, a flag `Secure` do cookie pode ser configurada por ambiente (habilitada por padrão em produção conforme a Constituição).
