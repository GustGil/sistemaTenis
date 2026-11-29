# Feature Specification: Coleta Básica Idempotente (Crawler, Scraper e Persistência)

**Feature Branch**: `002-idempotent-crawler-scraper`

**Created**: 2026-11-28

**Status**: Draft

**Input**: User description: "leia @docs/PRD.md especifique as funcionalidade do crawler, scraper e mongoDB, validando a qualidade de codigo e idepotencia"

## Clarifications

### Session 2026-11-28

- Q: Quando o repositório executa uma gravação idempotente para uma URL canônica que já existe no banco, o que deve acontecer? → A: Ignorar totalmente a atualização caso a URL já exista no banco (somente inserir inéditos, preservando integralmente o documento existente).
- Q: Qual deve ser o comportamento da operação de remoção (`DELETE`) de um tênis no repositório em relação ao próprio documento e às queries vinculadas? → A: Remoção física do tênis e limpeza/arquivamento das queries vinculadas pelo `sneaker_id`.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Descoberta Idempotente e Normalizada de URLs de Produtos (Priority: P1)

Como operador da plataforma, quero que o Crawler percorra páginas de navegação a partir de uma URL inicial configurável, normalize e classifique os links encontrados entre navegação e produto, e descarte URLs já cadastradas, para alimentar a extração apenas com novos modelos de tênis sem visitas redundantes.

**Why this priority**: A descoberta limpa, limitada e sem duplicidades de URLs de produtos é a porta de entrada de todo o pipeline de dados do catálogo.

**Independent Test**: Pode ser testada executando o Crawler contra um conjunto controlado de páginas contendo links de navegação, links de produtos inéditos, links duplicados (com fragmentos/variações) e links já existentes no repositório, verificando que apenas as URLs canônicas inéditas são retornadas.

**Acceptance Scenarios**:

1. **Given** uma URL inicial válida, domínios permitidos e uma lista de URLs já persistidas no repositório, **When** o Crawler executa a varredura, **Then** links de navegação são visitados recursivamente até o limite configurado e apenas URLs canônicas de produtos ainda não cadastrados são coletadas.
2. **Given** múltiplos links apontando para o mesmo produto (com fragmentos `#` ou variações normalizáveis), **When** o Crawler processa os hiperlinks, **Then** a URL é normalizada antes da verificação e o produto aparece uma única vez na lista de saída.
3. **Given** duas execuções consecutivas do Crawler sobre o mesmo catálogo sem novos lançamentos, **When** a segunda execução ocorre, **Then** todas as URLs já cadastradas são ignoradas e nenhuma visita redundante de extração é disparada.

---

### User Story 2 - Extração Estruturada, Validação e Descarte de HTML Bruto (Priority: P1)

Como operador da plataforma, quero que o Scraper extraia os atributos básicos (nome, categoria, preço e URL canônica) de cada URL descoberta, valide os campos essenciais e descarte imediatamente o conteúdo HTML bruto, para manter o catálogo confiável e o armazenamento enxuto.

**Why this priority**: Sem extração validada e descarte imediato de payloads brutos, o repositório acumularia registros incompletos ou dados HTML desnecessários.

**Independent Test**: Pode ser testada submetendo páginas HTML válidas e páginas com seletores ausentes/erros HTTP ao Scraper, verificando que produtos válidos recebem status `"pending"`, páginas inválidas não geram gravação parcial e nenhum conteúdo HTML bruto é persistido.

**Acceptance Scenarios**:

1. **Given** uma URL de produto com página HTML válida contendo nome, preço e categoria, **When** o Scraper processa a página, **Then** os dados estruturados são extraídos, a categoria é normalizada, o status inicial é definido como `"pending"` e o HTML bruto é descartado imediatamente após a extração.
2. **Given** uma lista com múltiplas URLs onde uma página retorna erro de rede ou não possui nome válido do produto, **When** o Scraper processa o lote, **Then** a URL com falha é registrada e ignorada sem interromper nem contaminar os atributos das demais URLs do lote.

---

### User Story 3 - Persistência Idempotente e Operações Completas no Repositório (Priority: P2)

Como operador da plataforma e consumidor interno do catálogo, quero que a camada de persistência garanta unicidade por URL canônica via operações idempotentes de gravação/atualização e suporte operações completas de leitura, atualização e remoção (`DELETE`), para evitar duplicatas e permitir manutenção segura dos registros.

**Why this priority**: Reexecuções do pipeline são esperadas; sem garantia de unicidade e *upsert* atômico no repositório, o banco acumularia documentos duplicados e ficaria sem suporte a remoção (`DELETE` pendente no PRD).

**Independent Test**: Pode ser testada executando gravações repetidas para a mesma URL canônica e executando operações de criação/atualização, leitura por identificador/filtros e remoção lógica ou física, confirmando contagem única de documentos e tratamento explícito de erros.

**Acceptance Scenarios**:

1. **Given** um produto já persistido com determinada URL canônica, **When** uma nova operação de gravação inicial ocorre para a mesma URL canônica, **Then** a operação é idempotente e ignora a atualização, preservando o documento existente sem criar duplicatas.
2. **Given** um produto persistido identificado pelo seu ID único, **When** uma operação de leitura, atualização ou remoção (`DELETE`) é solicitada, **Then** o repositório executa a operação solicitada com validação do identificador e retorna erro explícito caso o registro não exista.

---

### User Story 4 - Qualidade de Código, Isolamento de Estado e Observabilidade (Priority: P3)

Como mantenedor do sistema, quero que Crawler, Scraper e Repositório operem sem estado global mutável compartilhado entre execuções, sem interrupções abruptas (`panic`) em erros recuperáveis e com testes automatizados de contrato e idempotência, para garantir entregas sólidas, previsíveis e fáceis de manter.

**Why this priority**: Elimina acoplamentos frágeis identificados no código atual (como estado global, handlers acumulados por link e erros não tratados) e assegura conformidade com os portões de qualidade do projeto.

**Independent Test**: Pode ser testada executando múltiplas instâncias/execuções sequenciais de Crawler e Scraper em testes automatizados, verificando ausência de vazamento de estado entre execuções, propagação correta de erros e cobertura da suíte de testes.

**Acceptance Scenarios**:

1. **Given** duas execuções independentes do Crawler ou Scraper com configurações distintas dentro do mesmo processo, **When** ambas são executadas em sequência, **Then** a segunda execução não herda contadores, mapas em memória ou callbacks acumulados da primeira.
2. **Given** uma falha de conexão, configuração ausente ou erro de leitura no repositório, **When** a operação é executada, **Then** o erro é retornado de forma explícita com contexto claro para o chamador sem encerramento abrupto da aplicação.

---

### Edge Cases

- O que acontece quando a URL inicial ou uma URL encontrada pertence a um domínio fora da lista permitida? O Crawler DEVE ignorar o link sem realizar requisição externa.
- O que acontece quando o limite máximo de páginas de navegação é atingido? O Crawler DEVE encerrar a descoberta de novas páginas de navegação de forma limpa, retornando os produtos válidos já encontrados até aquele momento.
- O que acontece quando duas URLs distintas são extraídas em sequência pelo mesmo Scraper? Os callbacks/extratores não podem sobrescrever dados de um produto com atributos residuais de outro produto.
- O que acontece quando o repositório recebe um identificador inválido ou solicitação de desconexão com conexão já encerrada/nula? Deve validar o estado de entrada e retornar erro claro (ou encerrar sem falha quando já desconectado) sem causar falhas de ponteiro nulo.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O Crawler DEVE aceitar configuração explícita de URL inicial, domínios permitidos e limite máximo de páginas de navegação por execução, sem depender de valores fixos globais.
- **FR-002**: O Crawler DEVE normalizar todas as URLs descobertas (removendo fragmentos e espaços excedentes), classificar entre links de navegação e links de produto, e ignorar links de produtos já cadastrados no repositório.
- **FR-003**: O Crawler e o Scraper DEVEM manter estado isolado por instância/execução, evitando variáveis globais mutáveis compartilhadas entre execuções e evitando acúmulo de callbacks de extração por URL.
- **FR-004**: O Scraper DEVE extrair nome, categoria (normalizada), preço e URL canônica de cada produto, atribuir o status inicial `"pending"` e descartar imediatamente o HTML/texto bruto após a extração.
- **FR-005**: O Scraper DEVE validar os campos mínimos obrigatórios (URL canônica e nome não vazio) antes de enviar o produto para persistência, isolando falhas por URL sem interromper o lote.
- **FR-006**: O repositório de dados DEVE garantir unicidade por URL canônica (índice único) e realizar persistência idempotente (inserir apenas se inédito, ignorando sem erro quando a URL já existir), impedindo documentos duplicados para a mesma URL em reexecuções.
- **FR-007**: O repositório de dados DEVE implementar operações completas de ciclo de vida (`CREATE`/`UPSERT`, `READ` por ID e por parâmetros/status, `UPDATE` e `DELETE`), além de abertura e fechamento seguro de conexão. A operação `DELETE` DEVE remover fisicamente o produto e limpar/arquivar eventuais queries vinculadas ao seu identificador para evitar registros órfãos.
- **FR-008**: Todas as camadas (Crawler, Scraper e Repositório) DEVEM retornar e propagar erros explícitos com contexto, eliminando interrupções abruptas (`panic`) em fluxos operacionais e respeitando cancelamento por contexto/timeout.
- **FR-009**: O sistema DEVE emitir logs/eventos estruturados para descoberta de produtos, falhas de extração e operações de persistência, permitindo rastreabilidade e futura integração com monitoramento em tempo real.

### Key Entities

- **Produto / Tênis (Sneaker)**: Representa um calçado coletado na etapa inicial, contendo identificador único, URL canônica (chave natural única), nome, categoria normalizada, preço, status no ciclo de vida (`"pending"` na criação) e timestamps de criação/atualização.
- **Execução de Coleta (Crawl/Scrape Run)**: Representa uma execução isolada e configurável (URL inicial, domínios permitidos, limite de páginas, conjunto de URLs conhecidas), garantindo reprodutibilidade e ausência de vazamento de estado entre execuções.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% das reexecuções do fluxo de coleta e persistência sobre as mesmas URLs resultam em 0 documentos duplicados no repositório para a mesma URL canônica.
- **SC-002**: 100% dos registros persistidos pelo Scraper contêm URL canônica e nome válidos, com 0 payloads HTML ou texto bruto armazenados no banco de dados.
- **SC-003**: 100% das operações de criação/upsert, leitura, atualização e remoção (`DELETE`) no repositório propagam erros explícitos em falhas sem causar interrupção abrupta (`panic`).
- **SC-004**: Execuções sequenciais independentes do Crawler e Scraper dentro do mesmo processo mantêm 0 vazamento de estado (contadores, mapas de visitados ou callbacks residuais) entre uma execução e outra.

## Assumptions

- A extração inicial (Etapa 1 do PRD) continua suportando os seletores da marca inicial (`nike.com`) como estratégia/adaptador padrão, mas estruturada de forma configurável para facilitar extensão a outras marcas.
- O armazenamento utiliza a coleção de produtos do banco documental já configurada no repositório, preservando compatibilidade com os consumidores existentes da Etapa 2 (`queryGenerator` / `queryStorage`).
- Esta especificação foca exclusivamente na Etapa 1 (Crawler, Scraper) e na camada de persistência MongoDB (incluindo CRUD completo com `DELETE`), não incluindo endpoints HTTP públicos (Gin) nem integração com LLM/Search API.
