# Feature Specification: Validação de Estrutura, Coesão e Motor de Rating (Etapa 4)

**Feature Branch**: `005-validation-rating-engine`

**Created**: 2026-11-28

**Status**: Draft

**Input**: User description: "leia o @PRD.md e verifique e especifique o necessario para realizar a etapa 4, de forma com que o codigo cumpra com os criterios de sucesso, sendo idepotente e escalavel"

## Clarifications

### Session 2026-11-28

- Q: Quando a Etapa 4 reprovar um tênis na validação determinística, coesão semântica ou geração de ratings, para qual estado o *rollback* deve retorná-lo e qual o estado final ao atingir o limite de tentativas? → A: Até 3 tentativas, retornar o tênis para `"generated queries"` (para recoleta na Etapa 3); ao exceder o limite máximo, marcar o tênis como `"validation_failed"`.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Validação Determinística de Estrutura e Coesão Semântica (Priority: P1)

Como operador da plataforma, quero que cada tênis com dados extraídos (`"data_extracted"`) passe por uma validação determinística de estrutura e limites seguida de uma checagem de coesão semântica, para garantir que apenas especificações íntegras, completas e livres de inconsistências avancem para pontuação e vetorização.

**Why this priority**: Sem validação rigorosa antes da atribuição de notas e indexação vetorial, dados inconsistentes ou incompletos contaminariam os filtros da API e as recomendações do sistema.

**Independent Test**: Pode ser testada submetendo tênis em `"data_extracted"` com especificações válidas, dimensões negativas ou especificações técnicas inconsistentes/vazias, verificando que apenas registros válidos avançam e registros inválidos acionam *rollback* sem gravação parcial.

**Acceptance Scenarios**:

1. **Given** um tênis em status `"data_extracted"` com dimensões não negativas e especificações técnicas coerentes, **When** a camada de validação executa as checagens determinísticas e semânticas, **Then** o tênis é aprovado para o cálculo de ratings.
2. **Given** um tênis com valores estruturais inválidos (ex.: dimensões negativas ou todos os atributos técnicos vazios) ou reprovado na checagem semântica, **When** a validação executa, **Then** a falha é detectada antes da pontuação e nenhum rating parcial é persistido.

---

### User Story 2 - Motor de Rating com Normalização Inteira `0–100` (Priority: P1)

Como operador da plataforma, quero que o motor de rating interprete as especificações técnicas e evidências disponíveis do tênis para calcular e normalizar as pontuações de amortecimento, aderência, conforto, peso e durabilidade exclusivamente como inteiros no intervalo `0–100`, transicionando o tênis para `"data fully collected"`, para viabilizar filtros exatos por intervalo e comparação lado a lado.

**Why this priority**: A pontuação padronizada inteira (`0–100`) é requisito explícito do PRD e da Constituição para eliminar imprecisões de ponto flutuante nas consultas filtradas e alimentar o comparador da API.

**Independent Test**: Pode ser testada processando um tênis validado em `"data_extracted"`, verificando que todos os 5 atributos de rating retornam inteiros válidos entre `0` e `100`, são persistidos no produto e o status transiciona atomicamente para `"data fully collected"`.

**Acceptance Scenarios**:

1. **Given** um tênis aprovado na validação estrutural e semântica, **When** o motor de rating executa a normalização interpretativa, **Then** gera pontuações inteiras dentro da faixa `0–100` para `cushioning`, `grip`, `comfort`, `weight` e `durability`, persiste os ratings no tênis e atualiza o status para `"data fully collected"`.
2. **Given** uma resposta do provedor de inteligência artificial com qualquer pontuação fora de `0–100` ou formato inválido, **When** a validação pós-geração executa, **Then** a resposta é rejeitada integralmente sem persistir ratings inválidos.

---

### User Story 3 - Idempotência, Rollback Controlado e Escalabilidade Concorrente (Priority: P2)

Como mantenedor do sistema, quero que a Etapa 4 reivindique atomicamente cada tênis elegível, execute em *worker pool* concorrente com cancelamento gracioso, limite ciclos de *rollback* em falhas persistentes e emita eventos estruturados, para escalar o processamento sem duplicidade nem loops infinitos.

**Why this priority**: Garante que múltiplos workers não processem o mesmo tênis simultaneamente e que falhas na validação/rating sejam recuperáveis e observáveis em tempo real.

**Independent Test**: Pode ser testada executando múltiplos workers concorrentes sobre um lote em `"data_extracted"` e reexecutando sobre tênis já em `"data fully collected"`, confirmando reivindicação única, 0 reprocessamentos idempotentes e respeito ao limite máximo de retentativas.

**Acceptance Scenarios**:

1. **Given** dois workers concorrentes processando o mesmo catálogo em `"data_extracted"`, **When** ambos reivindicam trabalho, **Then** cada tênis é reivindicado atomicamente por no máximo um worker.
2. **Given** um tênis já no status `"data fully collected"`, **When** o processo da Etapa 4 executa novamente, **Then** o tênis não é reprocessado e seus ratings permanecem íntegros.
3. **Given** reprovação na validação/coesão ou erro na geração de ratings, **When** o *rollback* controlado é acionado dentro do limite máximo configurado, **Then** o tênis retorna ao estágio de recuperação apropriado (ou marca falha recuperável ao atingir o limite) emitindo evento estruturado.

---

### Edge Cases

- O que acontece quando um tênis possui dimensões zeradas (não informadas pelas fontes), mas possui `technical_specs` completos? Dimensões iguais a `0` DEVEM ser aceitas como ausentes, enquanto valores negativos (`< 0`) DEVEM ser rejeitados pela validação determinística.
- O que acontece quando um worker é interrompido abruptamente durante a Etapa 4? O uso de reivindicação com *lease* expirável deve permitir recuperação automática sem deixar o tênis preso indefinidamente.
- O que acontece quando a lista de tênis em `"data_extracted"` está vazia? O processo DEVE encerrar de forma limpa com zero erros.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O sistema DEVE reivindicar atomicamente tênis em status `"data_extracted"` (ou com *lease* expirado em processamento da Etapa 4), impedindo execução concorrente duplicada para o mesmo tênis.
- **FR-002**: O sistema DEVE executar validação determinística prévia verificando presença do nome, dimensões não negativas (`>= 0`) e existência de pelo menos um atributo técnico relevante em `technical_specs`.
- **FR-003**: O sistema DEVE executar checagem de coesão semântica via provedor de inteligência artificial desacoplado (contrato JSON Schema estrito) garantindo consistência das especificações antes da pontuação.
- **FR-004**: O sistema DEVE calcular e normalizar as pontuações de `cushioning`, `grip`, `comfort`, `weight` e `durability` exclusivamente como números inteiros no intervalo `0–100` usando saída estruturada validada.
- **FR-005**: O sistema DEVE validar estritamente que todos os 5 atributos de rating estão entre `0` e `100` antes de persistir, rejeitando integralmente qualquer resposta inválida.
- **FR-006**: Em caso de aprovação, o sistema DEVE persistir os ratings validados e transicionar atomicamente o status do tênis para `"data fully collected"`.
- **FR-007**: Em caso de reprovação na validação determinística, coesão semântica ou erro no motor de rating, o sistema DEVE acionar *rollback* controlado sem gravar ratings parciais, retornando o tênis para `"generated queries"` (até o limite configurável de 3 tentativas) ou marcando como `"validation_failed"` ao exceder o limite.
- **FR-008**: O sistema DEVE processar lotes em *worker pool* com concorrência configurável e cancelamento gracioso via contexto, isolando falhas por tênis.
- **FR-009**: O sistema DEVE emitir eventos/logs estruturados para início de validação, transição para `"data fully collected"`, *rollbacks* e falhas, compatíveis com streaming em tempo real.

### Key Entities

- **Tênis (Sneaker)**: Entidade do catálogo que recebe `ratings` inteiros (`0–100`) e avança de `"data_extracted"` para `"data fully collected"` (ou retorna em *rollback* / falha recuperável).
- **Resultado de Validação Semântica (CohesionOutcome)**: Decisão estruturada indicando aprovação (`approved`), justificativa e inconsistências detectadas.
- **Ratings Normalizados (Ratings)**: Conjunto de 5 pontuações inteiras (`0–100`): `cushioning`, `grip`, `comfort`, `weight` e `durability`.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% dos tênis persistidos no status `"data fully collected"` possuem todos os 5 ratings como inteiros estritamente dentro do intervalo `0–100`.
- **SC-002**: 100% das execuções concorrentes sobre o mesmo lote reivindicam cada tênis no máximo 1 vez, e reexecuções sobre tênis já `"data fully collected"` resultam em 0 reprocessamentos.
- **SC-003**: 100% das falhas de validação determinística ou coesão semântica abortam antes da persistência de ratings, resultando em 0 ratings parciais gravados.
- **SC-004**: Toda transição para `"data fully collected"` e todo *rollback* acionado emitem evento estruturado rastreável.

## Assumptions

- Os tênis elegíveis para a Etapa 4 encontram-se em `"data_extracted"` produzidos pela Etapa 3 (`004-agentic-collector`), com `dimensions` e `technical_specs` preenchidos.
- O cálculo de ratings utiliza as especificações técnicas extraídas e o conhecimento interpretativo do provedor de IA configurado (sem depender de armazenamento de HTML bruto, já descartado na Etapa 3).
- A vetorização (`Gemini Embeddings`, 768 dimensões) e indexação no MongoDB Atlas Vector Search pertencem à Etapa 5 do PRD e serão especificadas em seguida.
