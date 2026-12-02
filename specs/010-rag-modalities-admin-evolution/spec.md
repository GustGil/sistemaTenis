# Feature Specification: Evolução do Recomendador IA, Busca por Modalidade, Comparador, Pipeline de Coleta e Governança Admin

**Feature Branch**: `010-rag-modalities-admin-evolution`

**Created**: 2026-12-02

**Status**: Clarified

**Input**: User description: "Evolução do Recomendador IA, Busca por Modalidade, Comparador, Pipeline de Coleta e Governança Admin (RF01–RF11)"

## Clarifications

### Session 2026-12-02

- Q: O consultor conversacional (`/chat`) deve exigir usuário autenticado para iniciar sessões e enviar feedback? → A: Sim, exige usuário autenticado (comportamento atual) para conversar, persistir histórico multi-turno e registrar feedback *Útil* / *Não útil*.
- Q: Qual padrão de rotas usar na busca por modalidade (`/api/v1/sneakers*` vs `/api/shoes*`)? → A: Usar exclusivamente as rotas oficiais existentes `/api/v1/sneakers` (com `?modality=&search=`) e `/api/v1/sneakers/modalities`.
- Q: Quantos tênis o comparador (`/compare`) deve suportar lado a lado? → A: Manter suporte de 2 a 4 tênis lado a lado (2 colunas em 1v1 e até 4 colunas em comparativo estendido), com selo *Melhor Escolha* no vencedor.
- Q: Quantas rodadas de perguntas de qualificação a IA deve fazer no máximo antes de recomendar? → A: Máximo de 1 rodada consolidada (2–3 perguntas objetivas) antes de recomendar na resposta seguinte, aceitando também pedido direto para pular.
- Q: Como a priorização comercial de marcas no `/admin` deve influenciar o ranqueamento e a `%` de aderência? → A: Aplicar bônus comercial somente no re-ranking de desempate/ordenação entre modelos aprovados pelo `similarity_threshold` técnico, sem alterar a `%` de aderência técnica exibida.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Recomendador IA Qualificado, Aderência Dinâmica e Fontes (Priority: P1)

Um atleta acessa o consultor conversacional (`/chat`) buscando recomendação de tênis. Quando envia uma solicitação ampla (ex.: *"quero um tênis bom para treinar"*), o assistente faz perguntas curtas e direcionadas (modalidade, tipo de uso/pisada, objetivo, orçamento ou preferência de amortecimento) antes de concluir. Quando já há contexto suficiente, o sistema reescreve a busca usando o histórico recente, aplica filtros de metadados e regras comerciais/guardrails vigentes, ranqueia os candidatos e apresenta 1, 2 ou 3 tênis conforme a faixa de aderência (`>= 90%` → 1; `78%–89%` → 2; `< 78%` acima do mínimo → 3), exibindo a porcentagem de aderência, links das fontes e botões **"Útil"** e **"Não útil"** para feedback imediato.

**Why this priority**: É o núcleo da experiência consultiva e de conversão da plataforma, unindo qualificação inteligente, precisão semântica e transparência de fontes.

**Independent Test**: Pode ser testado de forma independente no `/chat` enviando primeiro uma pergunta vaga (validando perguntas de qualificação), depois informando requisitos completos (validando recomendação de 1, 2 ou 3 modelos com `%` de aderência, fontes e registro de feedback positivo/negativo) e, por fim, enviando critério incompatível com qualquer modelo (validando fallback controlado).

**Acceptance Scenarios**:

1. **Given** uma solicitação vaga do usuário sem modalidade nem objetivo definidos, **When** a mensagem é enviada no `/chat`, **Then** o assistente responde com perguntas curtas de qualificação antes de listar recomendações finais.
2. **Given** uma solicitação com perfil claro e um modelo no catálogo com aderência `>= 90%`, **When** a recomendação é gerada, **Then** exatamente **1 tênis** é recomendado com sua porcentagem de aderência, fontes clicáveis e botões *Útil* / *Não útil*.
3. **Given** modelos compatíveis com aderência entre `78%` e `89%`, **When** a recomendação é gerada, **Then** **2 tênis** são exibidos com suas respectivas porcentagens e fontes.
4. **Given** modelos compatíveis com aderência abaixo de `78%` e acima do limiar mínimo configurado, **When** a recomendação é gerada, **Then** até **3 tênis** comparáveis são recomendados.
5. **Given** nenhum modelo atinge o limiar mínimo de rigor configurado, **When** a busca é executada, **Then** o sistema aciona o fallback controlado informando ausência de modelo validado compatível.
6. **Given** uma resposta exibida no `/chat`, **When** o usuário clica em **Útil** ou **Não útil**, **Then** o voto é persistido imediatamente vinculado à mensagem/sessão.

---

### User Story 2 - Busca por Modalidade, Ficha Rica de Produto e Comparador Lado a Lado (Priority: P2)

Um visitante explora o catálogo filtrando visualmente por modalidade esportiva (com contadores de modelos validados por modalidade) combinada com busca por nome/marca. Ao abrir um modelo, visualiza os badges de modalidade, a descrição editorial/técnica completa da linha e do calçado e a seção **"Atletas que usam este modelo"** (foto, nome e modalidade). Ao selecionar dois modelos para comparar, visualiza os dois cards lado a lado com destaque visual (*"Melhor Escolha"*) no vencedor geral, vencedor indicado atributo por atributo, bloco **"Tênis ideal para..."** em cada card e sugestões de pares concorrentes para novas comparações.

**Why this priority**: Melhora diretamente a descoberta orgânica por esporte, a autoridade técnica da ficha de produto e a tomada de decisão objetiva entre concorrentes.

**Independent Test**: Pode ser testado navegando pelo catálogo com filtro de modalidade + busca textual, abrindo uma ficha de tênis com descrição rica e atletas associados, e abrindo o comparador entre dois modelos.

**Acceptance Scenarios**:

1. **Given** o catálogo carregado com tênis validados em múltiplas modalidades, **When** o usuário seleciona uma modalidade esportiva, **Then** apenas modelos validados daquela modalidade são exibidos com os contadores atualizados, podendo combinar com busca textual e iniciar comparação ou consulta no chat.
2. **Given** um tênis enriquecido com descrição editorial, modalidades e lista de atletas, **When** o usuário acessa a página de detalhes do tênis, **Then** vê os badges de modalidade, a descrição completa e os cards de *"Atletas que usam este modelo"* com foto, nome e categoria.
3. **Given** dois tênis selecionados no comparador, **When** a tela de comparação é aberta, **Then** os cards aparecem lado a lado, o vencedor geral recebe destaque visual (*"Melhor Escolha"*), cada atributo técnico indica o vencedor, cada card exibe *"Tênis ideal para..."* e há sugestões de comparações recomendadas.

---

### User Story 3 - Fila de Verificação Humana e Extração Enriquecida no Pipeline (Priority: P3)

Durante o pipeline de coleta e validação, além de extrair descrição editorial/técnica, modalidades padronizadas e atletas de alto nível, o sistema retém automaticamente qualquer item com conflito entre fontes, falta de informações críticas, ambiguidades ou dados inválidos no estado `HUMAN_VERIFICATION` com o motivo explícito (`conflict_reason`), impedindo sua publicação no catálogo ativo ou no índice vetorial. No painel administrativo (`/admin`), a aba **Verificação Humana** lista esses itens permitindo ao administrador editar campos e **Aprovar** (publica no catálogo e dispara indexação vetorial) ou **Reprovar** (descarta a extração atual e recoloca o modelo na fila do coletor para nova coleta do zero).

**Why this priority**: Garante qualidade e confiabilidade do catálogo sem intervenção no código e sem contaminar a busca semântica com dados inconsistentes.

**Independent Test**: Pode ser testado com um item retido em `HUMAN_VERIFICATION`, verificando que ele não aparece no catálogo público, testando edição + aprovação (migração para catálogo + vetorização) e testando reprovação (retorno automático à fila de coleta).

**Acceptance Scenarios**:

1. **Given** um tênis cujo resultado de coleta/validação apresenta conflito entre fontes ou ausência de dados críticos, **When** a validação é concluída, **Then** o item é salvo com status `HUMAN_VERIFICATION` e `conflict_reason` preenchido, permanecendo invisível ao catálogo público e à busca vetorial.
2. **Given** um item na aba *Verificação Humana* no `/admin`, **When** o administrador revisa/edita os dados e clica em **Aprovar**, **Then** o item é salvo no catálogo ativo e entra no fluxo de indexação vetorial.
3. **Given** um item na aba *Verificação Humana* no `/admin`, **When** o administrador clica em **Reprovar**, **Then** a extração atual é descartada e o tênis volta automaticamente para a fila inicial do coletor.

---

### User Story 4 - Governança Admin em Tempo Real, Raio-X RAG e Auditoria de Conversas (Priority: P4)

Administradores acessam no `/admin` controles em tempo real (persistidos em configurações do sistema e lidos a cada requisição sem redeploy): um controle deslizante para ajustar o rigor/limiar mínimo de similaridade (`similarity_threshold`) e regras de priorização comercial de marcas compatíveis. Além disso, contam com a aba **Auditoria de Conversas da IA** (com filtros rápidos por *Feedback Positivo*, *Feedback Negativo*, *Sem Feedback*, *Requer Atenção* e *Guardrail Acionado* e visão detalhada de histórico, fluxo RAG, trechos recuperados com scores, tokens de entrada/saída e latência em `ms`). Quando autenticados como administradores no `/chat`, visualizam uma aba lateral em tempo real com os trechos exatos recuperados e os tempos de resposta (`ms` vetorial, `ms` geração e total), oculta para usuários comuns.

**Why this priority**: Dá autonomia operacional para calibrar precisão, regras de negócio e custos/latência da IA sem depender de novos deploys.

**Independent Test**: Pode ser testado alterando o slider de rigor e a priorização de marca no `/admin` e observando mudança imediata na próxima chamada ao `/chat`, verificando a visibilidade do painel lateral apenas para admin e filtrando/inspecionando sessões na auditoria.

**Acceptance Scenarios**:

1. **Given** um administrador alterando o slider de rigor (`similarity_threshold`) ou regras de priorização comercial no `/admin`, **When** salva a configuração, **Then** a próxima interação no `/chat` já aplica o novo limiar e a priorização sem reiniciar ou fazer redeploy.
2. **Given** um usuário autenticado como **Administrador** no `/chat`, **When** recebe uma resposta da IA, **Then** o painel lateral direito exibe em tempo real os trechos recuperados (produto, score e texto) e o breakdown de latência (`ms` busca vetorial, `ms` geração e total).
3. **Given** um usuário comum (não administrador) no `/chat`, **When** interage com o chat, **Then** o painel lateral de diagnóstico RAG não é exibido nem acessível.
4. **Given** conversas registradas com diferentes feedbacks, latências e acionamentos de guardrail, **When** o administrador usa os 5 filtros na aba de Auditoria e clica em uma conversa, **Then** visualiza histórico completo, fluxo RAG, chunks com scores, tokens (entrada/saída) e tempo de resposta de cada turno.

---

### Edge Cases

- O que acontece quando um tênis retido em `HUMAN_VERIFICATION` possui links de fotos de atletas inválidos ou inacessíveis? O frontend exibe fallback visual limpo sem quebrar o layout dos cards e o administrador pode editar/remover a entrada na fila de verificação.
- O que acontece quando uma busca por modalidade não possui nenhum tênis validado ainda? A modalidade exibe contador `0` (ou estado vazio informativo) e o usuário é orientado a limpar filtros ou escolher outra modalidade.
- O que acontece se o usuário selecionar o mesmo tênis nos dois lados do comparador ou enviar menos de dois modelos? O comparador impede comparação duplicada e orienta a seleção de dois modelos distintos.
- O que acontece quando o administrador ajusta o `similarity_threshold` para um valor muito alto e nenhum produto atinge o limiar? O chat aciona o guardrail/fallback controlado e registra o turno com marcador de *Guardrail Acionado* para auditoria.
- O que acontece se o usuário enviar múltiplas mensagens seguidas na mesma sessão de chat com mudanças de preferência (ex.: troca de modalidade ou orçamento)? O rewriter de query considera o histórico recente e prioriza as restrições mais atuais informadas pelo usuário.
- O que acontece se a conversão ou extração de metadados na pergunta do usuário for ambígua? A IA faz perguntas curtas de qualificação em vez de aplicar filtros incorretos silenciosamente.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O pipeline de extração DEVE capturar e normalizar descrição editorial/técnica da linha e do calçado, lista padronizada de modalidades esportivas (`modalities`) e lista estruturada de atletas (`athlete_name`, `sport_or_category`, `photo_url`).
- **FR-002**: A página de detalhes do produto DEVE exibir os badges de modalidades, a descrição completa com hierarquia visual clara e a seção **"Atletas que usam este modelo"** com cards contendo foto, nome e categoria/modalidade.
- **FR-003**: O pipeline de coleta/validação DEVE reter registros com conflito entre fontes, ausência de dados críticos, ambiguidades ou dados inválidos no status `HUMAN_VERIFICATION` com `conflict_reason` explícito, excluindo-os do catálogo ativo e da indexação vetorial.
- **FR-004**: O painel `/admin` DEVE oferecer a aba **"Verificação Humana"** listando registros retidos com fontes, campos editáveis, ação **Aprovar** (publica no catálogo ativo e dispara indexação vetorial) e ação **Reprovar** (descarta extração atual e recoloca na fila do coletor do zero).
- **FR-005**: O sistema DEVE estender as rotas oficiais existentes (`/api/v1/sneakers` com suporte a `?modality=<slug>&search=<termo>` e `/api/v1/sneakers/modalities`) para consultar modalidades disponíveis com contagem de modelos validados e filtrar o catálogo por modalidade exata combinada com busca textual por nome/marca, permitindo iniciar comparação ou consulta ao chat a partir dos resultados.
- **FR-006**: O comparador DEVE suportar de 2 a 4 tênis exibidos lado a lado, destacar visualmente o vencedor geral (*"Melhor Escolha"*), indicar o vencedor em cada atributo técnico (amortecimento, estabilidade, peso, drop, durabilidade, retorno de energia, preço), exibir o bloco **"Tênis ideal para..."** em cada card e sugerir pares recomendados para comparação.
- **FR-007**: O motor RAG DEVE executar reescrita/expansão de query com base no histórico recente da conversa, combinar busca vetorial semântica com filtros de metadados extraídos da intenção (modalidade, faixa de preço, marca, peso, drop) e aplicar re-ranking com corte pelo `similarity_threshold` ativo.
- **FR-008**: O chat `/chat` DEVE exigir usuário autenticado para persistir sessões/turnos e realizar no máximo 1 rodada consolidada de qualificação (2–3 perguntas curtas e direcionadas) quando a solicitação inicial do usuário for ampla ou vaga antes de entregar a recomendação no turno seguinte, aceitando pedido direto para pular.
- **FR-009**: Cada recomendação no `/chat` DEVE exibir porcentagem de aderência técnica (`%`), fontes de dados clicáveis e botões **"Útil"** e **"Não útil"** com persistência imediata vinculada à mensagem/sessão do usuário autenticado.
- **FR-010**: O recomendador DEVE aplicar cardinalidade dinâmica conforme a aderência técnica: `>= 90%` → 1 tênis; `78%–89%` → 2 tênis; `< 78%` (acima do mínimo dos guardrails) → 3 tênis; e fallback controlado quando nenhum modelo atingir o rigor mínimo.
- **FR-011**: O `/chat` DEVE exibir uma aba lateral fixa à direita em tempo real apenas para usuários **Administradores**, contendo os trechos vetoriais recuperados (produto, score e texto) e o breakdown de latência (`ms` busca vetorial, `ms` geração e total).
- **FR-012**: O `/admin` DEVE persistir configurações dinâmicas (`system_settings`) lidas a cada requisição do `/chat` sem redeploy, incluindo controle deslizante de rigor (`similarity_threshold`) e regras ativas de priorização comercial aplicadas exclusivamente no re-ranking de desempate/ordenação entre modelos aprovados pelo threshold técnico, sem inflar a `%` de aderência técnica exibida.
- **FR-013**: O `/admin` DEVE incluir aba de **Auditoria de Conversas da IA** com os 5 filtros (*Feedback Positivo*, *Feedback Negativo*, *Sem Feedback*, *Requer Atenção*, *Guardrail Acionado*) e inspeção detalhada (histórico completo, fluxo RAG, chunks e scores utilizados, consumo de tokens entrada/saída e latência por turno).
- **FR-014**: Todas as telas afetadas (catálogo/modalidades, `/chat`, comparador, detalhes do produto e `/admin`) DEVEM passar por revisão transversal de UI/UX garantindo padronização de espaçamentos, hierarquia tipográfica, contraste, skeletons de loading, estados vazios, toasts/badges de ação e responsividade desktop/mobile.

### Key Entities

- **Sneaker (Produto)**: Representa o calçado catalogado; passa a incluir descrição editorial/técnica rica, lista padronizada de `modalities`, lista de `athletes` (`athlete_name`, `sport_or_category`, `photo_url`), resumo de uso (*"Tênis ideal para..."*), status operacional incluindo `HUMAN_VERIFICATION` e `conflict_reason`.
- **Modality (Modalidade Esportiva)**: Categoria esportiva padronizada associada aos calçados (ex.: Corrida de Rua, Trail Running, Basquete, Treino/Academia, Tênis/Quadra, Vôlei, Casual/Uso Diário) com contagem de modelos validados.
- **SystemSettings (Configurações Dinâmicas)**: Registro único/versionado em tempo de execução contendo `similarity_threshold` e regras de priorização comercial por marca.
- **ChatSession & ChatTurn (Sessão e Turno de Conversa)**: Registro completo de cada sessão e turno no `/chat`, armazenando perguntas, respostas, query reescrita, filtros extraídos, chunks vetoriais recuperados com scores, métricas de aderência, tokens (entrada/saída), tempos de execução (`ms`), flag de guardrail acionado e feedback do usuário (*Útil* / *Não útil*).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% dos tênis retidos por conflito/dados insuficientes ficam isolados em `HUMAN_VERIFICATION` sem aparecer no catálogo público ou busca vetorial até aprovação humana.
- **SC-002**: Alterações de `similarity_threshold` ou priorização comercial salvas no `/admin` passam a refletir no comportamento do `/chat` na requisição imediatamente seguinte, com **0 segundos** de downtime e sem redeploy.
- **SC-003**: A seleção de qualquer modalidade no catálogo filtra os resultados e atualiza contadores em menos de 500ms em condições normais de operação.
- **SC-004**: 100% das recomendações entregues pelo `/chat` obedecem à regra de cardinalidade dinâmica (1, 2 ou 3 modelos conforme faixa de aderência) e exibem porcentagem de aderência, fontes e controles de feedback.
- **SC-005**: 100% dos turnos do `/chat` ficam rastreáveis na Auditoria de Conversas com histórico, chunks/scores, consumo de tokens e latência detalhada (`ms`), e o painel lateral de diagnóstico no `/chat` é visível exclusivamente para administradores.
- **SC-006**: O comparador exibe 2 modelos lado a lado em desktop e em layout responsivo móvel, com vencedor geral destacado, vencedor indicado em 100% dos atributos técnicos comparáveis, bloco *"Tênis ideal para..."* e sugestões de comparação.

## Assumptions

- As modalidades esportivas padronizadas iniciais serão: *Corrida de Rua*, *Trail Running*, *Basquete*, *Treino / Academia*, *Tênis / Quadra*, *Vôlei* e *Casual / Uso Diário*.
- O limiar padrão inicial de similaridade (`similarity_threshold`) para `system_settings` será um valor equilibrado (ex.: `0.70`) ajustável pelo administrador em tempo real via slider.
- A priorização comercial de marcas atua como bônus de ranqueamento apenas entre modelos que já atendam ao limiar técnico mínimo configurado nos guardrails, nunca forçando recomendação tecnicamente incompatível.
- A autenticação e controle de perfil existente (`admin` vs usuário comum) será reutilizada para restringir `/admin` e a aba lateral de diagnóstico RAG no `/chat`.
- Para ambientes com restrição de compatibilidade de rotas, a evolução de endpoints de catálogo manterá compatibilidade retroativa com as rotas já existentes na plataforma.
