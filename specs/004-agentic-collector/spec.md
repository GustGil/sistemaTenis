# Feature Specification: Collector Agêntico e Extração Estruturada (Etapa 3)

**Feature Branch**: `004-agentic-collector`

**Created**: 2026-11-28

**Status**: Draft

**Input**: User description: "leia o @PRD.md e verifique e especifique o necessario para realizar a etapa 3, de forma com que o codigo cumpra com os criterios de sucesso, sendo idepotente e escalavel"

## Clarifications

### Session 2026-11-28

- Q: Quando a extração técnica da Etapa 3 for aprovada pelo avaliador agêntico, qual deve ser o status persistido no tênis ao final desta etapa? → A: Transicionar para `"data_extracted"` ao aprovar na Etapa 3, reservando `"data fully collected"` para após a Etapa 4 (validação/ratings).

### Session 2026-11-29

- Q: Quando a extração de um tênis falhar por falta de dados nas páginas baixadas (mas ainda houver tentativas restantes em `collection_attempts < MaxRetries`), para qual estado o tênis deve ir? (FR-007) → A: Permanecer na Etapa 3 (`"generated queries"`), registrar as URLs já testadas em `tried_urls` para baixar novas URLs das queries existentes na próxima tentativa, e só encerrar em `"collection_failed"` (arquivando as queries) ao esgotar `MaxRetries`.
- Q: Como o Collector deve tratar falhas de infraestrutura ou limite de cota (como erro `429 RESOURCE_EXHAUSTED` do Gemini, erro `5xx` na API de busca ou cancelamento de contexto) durante o processamento de um tênis? (FR-007) → A: Liberar o tênis de volta para `"generated queries"` sem incrementar `collection_attempts` nem arquivar queries; se for erro de cota/rate-limit (`429`), pausar o lote do Collector e emitir evento SSE de alerta.
- Q: Quais campos extraídos devem ser exigidos como critério mínimo obrigatório para o avaliador unificado (`ExtractAndEvaluateSpecs`) aprovar a coleta de um tênis (`approved: true`)? (FR-006) → A: Exigir `cushioning_technology`, pelo menos 2 materiais principais (`upper`, `midsole` ou `outsole`) e no mínimo 1 evidência em `source_snippets` fiel ao texto; `dimensions` (mm), `outsole_pattern` e `lining` são preenchidos quando constarem nas fontes, sem causar rollback se omitidos pelo fabricante.
- Q: Na captura oportunista de `image_url` (`og:image` / `twitter:image`), qual regra de prioridade e obrigatoriedade o sistema deve seguir entre o Scraper inicial (Etapa 1) e as páginas externas da Etapa 3? (FR-003) → A: Priorizar a imagem extraída na Etapa 1 (`scraper/extract.go`); na Etapa 3, preencher `image_url` apenas se estiver vazio (usando a fonte aprovada de maior score com URL `https://` válida), sem reprovar a coleta caso nenhuma imagem seja encontrada.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Busca Web, Limpeza de Conteúdo e Extração Estruturada (Priority: P1)

Como operador da plataforma, quero que o Collector consuma as queries pendentes de busca de cada tênis no estado `"generated queries"`, pesquise fontes web confiáveis por meio de um provedor de busca desacoplado, baixe e limpe o texto das páginas retornadas, extraia os atributos técnicos estruturados via inteligência artificial e descarte imediatamente todo o conteúdo HTML/texto bruto, para enriquecer o catálogo com dados técnicos padronizados e armazenamento enxuto.

**Why this priority**: É a função central da Etapa 3 do PRD, transformando queries de pesquisa em especificações técnicas estruturadas prontas para validação, pontuação e recomendação.

**Independent Test**: Pode ser testada com um tênis em `"generated queries"` possuindo queries vinculadas, simulando resultados de busca e páginas HTML controladas, e verificando que as especificações técnicas (`dimensions`, `technical_specs`, materiais) são extraídas e persistidas, as queries usadas são marcadas como executadas e nenhum HTML/texto bruto é salvo.

**Acceptance Scenarios**:

1. **Given** um tênis em status `"generated queries"` com queries pendentes vinculadas, **When** o Collector inicia o processamento, **Then** o tênis transiciona atomicamente para `"collecting"`, as queries são executadas no provedor de busca, as URLs retornadas são deduplicadas e baixadas com extração de texto limpo, e os atributos técnicos estruturados são extraídos.
2. **Given** uma extração estruturada concluída com sucesso (ou após falha), **When** o ciclo de processamento do tênis termina, **Then** todo o HTML e texto bruto baixado das fontes é descartado imediatamente, mantendo no banco apenas dados estruturados e metadados de execução.
3. **Given** múltiplas queries para o mesmo tênis retornando URLs repetidas, **When** o Collector consolida as fontes, **Then** cada URL única é baixada no máximo uma vez por execução, economizando rede e cota de processamento.

---

### User Story 2 - Autoavaliação Agêntica e Rollback Controlado (Priority: P1)

Como operador da plataforma, quero que um avaliador agêntico inspecione a consistência e completude dos dados técnicos extraídos frente às fontes coletadas e acione um *rollback* controlado quando identificar lacunas críticas ou baixa qualidade, para evitar que dados incompletos ou alucinados sejam persistidos no catálogo.

**Why this priority**: A autoavaliação agêntica com *rollback* é requisito explícito da Etapa 3 do PRD e garante confiabilidade antes de o produto avançar para validação final e vetorização.

**Independent Test**: Pode ser testada simulando uma extração aprovada pelo avaliador e uma extração rejeitada por lacunas críticas, confirmando que na aprovação os dados são persistidos, enquanto na rejeição zero dados técnicos parciais são salvos, o *rollback* é registrado em evento estruturado e o tênis retorna ao estado anterior para nova tentativa (respeitando o limite máximo de retentativas).

**Acceptance Scenarios**:

1. **Given** dados técnicos extraídos que atendem aos critérios de completude e fidelidade às fontes segundo o avaliador agêntico, **When** a avaliação é aprovada, **Then** os atributos técnicos são persistidos no produto e as queries consumidas são marcadas como executadas.
2. **Given** dados extraídos com lacunas críticas ou inconsistências detectadas pelo avaliador agêntico, **When** o avaliador aciona *rollback* e `collection_attempts < MaxRetries`, **Then** nenhum dado técnico parcial é persistido no produto, as URLs já utilizadas são registradas em `tried_urls`, o tênis retorna para `"generated queries"` (sem regredir para a Etapa 2) para tentar o próximo lote de URLs candidatas e um evento estruturado de *rollback* é emitido.
3. **Given** um tênis que atingiu o limite máximo de *rollbacks* (`collection_attempts >= MaxRetries`) sem aprovação, **When** a falha é contabilizada, **Then** o tênis transiciona para `"collection_failed"`, as queries ativas são arquivadas (`"archived"`) e o ciclo é encerrado sem loop infinito.

---

### User Story 3 - Idempotência, Reivindicação Atômica e Escalabilidade Concorrente (Priority: P2)

Como mantenedor do sistema, quero que o processamento de lotes na Etapa 3 reivindique cada tênis atomicamente, processe múltiplos tênis e downloads de fontes com concorrência limitada e respeite cancelamento por contexto, para escalar a coleta com segurança sem duplicidade de trabalho entre workers.

**Why this priority**: Busca web e download de múltiplas URLs são operações de I/O intensivo; sem concorrência controlada e reivindicação atômica, o pipeline seria lento em escala ou sofreria condições de corrida entre workers.

**Independent Test**: Pode ser testada executando múltiplos workers concorrentes sobre o mesmo lote de tênis em `"generated queries"` e verificando que cada tênis é reivindicado por exatamente um worker, reexecuções sobre tênis já processados não duplicam buscas e o cancelamento de contexto interrompe o lote graciosamente.

**Acceptance Scenarios**:

1. **Given** dois workers executando simultaneamente sobre o mesmo conjunto de tênis em `"generated queries"`, **When** ambos tentam reivindicar trabalho, **Then** a transição `"generated queries"` → `"collecting"` é atômica e garante que cada tênis seja processado por apenas um worker.
2. **Given** um lote com múltiplos tênis e múltiplas URLs por tênis, **When** o Collector processa o lote, **Then** o paralelismo de workers e o download de páginas respeitam limites configuráveis de concorrência, timeouts e *rate-limiting*.
3. **Given** um sinal de parada/cancelamento durante a execução do Collector, **When** o cancelamento ocorre, **Then** requisições em andamento são encerradas graciosamente e tênis não finalizados não ficam presos permanentemente sem recuperação.

---

### Edge Cases

- O que acontece quando um tênis em `"generated queries"` não possui nenhuma query pendente vinculada? O sistema DEVE registrar inconsistência, evitar chamadas vazias ao provedor de busca e retornar o tênis para `"pending"` (ou marcar falha recuperável) com evento estruturado.
- O que acontece quando todas as URLs retornadas pelo provedor de busca falham no download (403, 404, timeout) ou retornam conteúdo vazio? O sistema DEVE acionar o fluxo de *rollback*/falha controlada sem persistir dados parciais e sem interromper outros tênis do lote.
- O que acontece quando um worker é interrompido abruptamente deixando um tênis preso em `"collecting"`? O sistema DEVE prever mecanismo de recuperação (ex.: expiração de *lease*/timeout de coleta ou reprocessamento explícito) para evitar bloqueio permanente.
- O que acontece quando uma página HTML contém scripts, estilos ou tamanho excessivo? A limpeza de HTML DEVE remover tags não textuais (`script`, `style`, `noscript`) e limitar o tamanho máximo do texto extraído enviado ao provedor de IA.
- O que acontece quando o provedor de IA ou de busca retorna erro transiente de infraestrutura (`5xx`, timeout de rede), cancelamento de contexto ou erro de cota/rate-limit (`429 RESOURCE_EXHAUSTED`)? O sistema DEVE liberar o tênis de `"collecting"` de volta para `"generated queries"` sem incrementar `collection_attempts` e sem arquivar queries; em caso de erro de cota (`429`), DEVE pausar o lote do Collector e emitir evento SSE de alerta.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O sistema DEVE selecionar e reivindicar atomicamente tênis no estado `"generated queries"`, transicionando-os para `"collecting"` antes de iniciar buscas web, impedindo processamento duplicado por múltiplos workers.
- **FR-002**: O sistema DEVE isolar a busca web atrás de uma interface de provedor de busca intercambiável, consumindo as queries pendentes vinculadas ao tênis (`sneaker_id`) e marcando as queries consumidas como executadas de forma idempotente.
- **FR-003**: O sistema DEVE consultar todas as queries pendentes do tênis, filtrar URLs ruidosas/não-HTML (PDFs, redes sociais, listagens, carrinho/login), ordenar as URLs deduplicadas priorizando domínios de review técnico e fichas oficiais (excluindo `tried_urls` já testadas), baixar o lote de maior score respeitando timeouts, limites de tamanho e concorrência controlada, e extrair texto limpo priorizando tabelas/seções técnicas. Para `image_url`, o sistema DEVE priorizar a imagem capturada na Etapa 1 (`scraper/extract.go`) e utilizar o `og:image`/`twitter:image` (`https://` válido) da fonte de maior score na Etapa 3 apenas como fallback quando `image_url` estiver vazio, sem jamais reprovar a coleta por ausência de imagem.
- **FR-004**: O sistema DEVE enviar o texto limpo para uma chamada única unificada de extração e autoavaliação estruturada (`ExtractAndEvaluateSpecs`, contrato JSON Schema estrito) via provedor de inteligência artificial desacoplado, capturando dimensões, especificações de amortecimento/solado, materiais por parte (`upper`, `midsole`, `outsole`, `lining`), citações curtas de evidência (`source_snippets` com `field`, `source_url` e `snippet <= 240` chars) e o veredito de avaliação (`approved`, `reason`, `missing_fields`).
- **FR-005**: O sistema DEVE descartar imediatamente todo conteúdo HTML e texto bruto após a extração (ou em caso de falha), proibindo qualquer persistência de payload bruto no banco de dados (permitindo apenas `source_snippets` curtos estruturados).
- **FR-006**: O avaliador unificado DEVE aprovar (`approved: true`) a extração quando as fontes comprovarem ao menos `cushioning_technology`, pelo menos 2 materiais principais (`upper`, `midsole` ou `outsole`) e no mínimo 1 evidência factual em `source_snippets` sem contradições; campos complementares (`dimensions` em mm, `outsole_pattern`, `lining`) DEVEM ser extraídos quando presentes nas fontes sem causar *rollback* caso omitidos pelo fabricante. Em caso de aprovação, persistir `dimensions`, `technical_specs`, `source_snippets` e `image_url` no produto e transicionar seu status para `"data_extracted"`; em caso de reprovação, acionar *rollback* controlado sem gravar dados parciais.
- **FR-007**: O sistema DEVE impor um limite máximo configurável de ciclos de *rollback* de qualidade (padrão: 3 tentativas) por tênis: enquanto `collection_attempts < MaxRetries`, registrar as URLs já testadas em `tried_urls` e retornar o tênis para `"generated queries"` (excluindo `tried_urls` nas tentativas seguintes para explorar novas fontes sem voltar à Etapa 2); ao atingir `MaxRetries`, arquivar as queries ativas (`"archived"`) e transicionar o tênis para `"collection_failed"`. Falhas transientes de infraestrutura (`429`, `5xx`, timeout de API ou cancelamento de contexto) NÃO DEVEM incrementar `collection_attempts` nem arquivar queries, devendo liberar o tênis para `"generated queries"` e pausar o lote com evento SSE caso uma cota (`429`) seja atingida.
- **FR-008**: O sistema DEVE processar lotes de tênis e downloads de fontes com concorrência limitada configurável (*worker pool* / semáforo) e cancelamento gracioso via contexto, isolando falhas por tênis.
- **FR-009**: O sistema DEVE emitir eventos e logs estruturados para cada transição de estado (`generated queries` → `collecting`), conclusão da extração, cada *rollback* executado pelo avaliador agêntico e eventuais falhas, compatíveis com streaming em tempo real.

### Key Entities

- **Tênis (Sneaker)**: Entidade central enriquecida na Etapa 3 com `dimensions` (`length_mm`, `width_mm`, `height_mm`, `foam_height_mm`), `technical_specs` (`cushioning_technology`, `outsole_pattern`, `materials_by_part`), `source_snippets` (`[]SourceEvidence` com `field`, `source_url`, `snippet <= 240` chars), `image_url` (`og:image` da Etapa 1 ou fallback da Etapa 3), `tried_urls` (`[]string`), contador de tentativas/rollbacks (`collection_attempts`) e timestamps.
- **Query de Busca (Search Query)**: Entidade vinculada por `sneaker_id` consumida na Etapa 3, transitando de `"pending_search"` para `"executed"` na aprovação (ou `"archived"` ao esgotar `MaxRetries` em `"collection_failed"`).
- **Resultado Unificado de Extração e Avaliação (`ExtractionEvaluationResult`)**: Contrato único estruturado contendo os dados extraídos (`dimensions`, `technical_specs`, `source_snippets`) e a decisão do avaliador (`evaluation`: `approved`, `reason`, `missing_fields`).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% das execuções concorrentes sobre o mesmo lote reivindicam cada tênis no máximo 1 vez, com 0 execuções duplicadas simultâneas para o mesmo tênis.
- **SC-002**: 100% dos payloads HTML e textos brutos coletados são descartados após o processamento, resultando em 0 bytes de conteúdo HTML armazenados no banco de dados.
- **SC-003**: 100% das rejeições do avaliador agêntico acionam *rollback* sem persistir atributos técnicos parciais e emitem evento estruturado de *rollback*, encerrando com segurança ao atingir o limite máximo de tentativas.
- **SC-004**: O Collector escala o processamento de lotes com concorrência configurável e deduplicação de URLs por tênis, reduzindo requisições redundantes de download em 100% para URLs repetidas no mesmo ciclo.

## Assumptions

- A Etapa 3 foca na coleta web (`SearchProvider`), download/limpeza, extração estruturada (`dimensions` e `technical_specs`), autoavaliação agêntica com *rollback* e persistência dos dados técnicos; a etapa seguinte de normalização de ratings (`0–100`) e transição final para `"data fully collected"` pertence à Etapa 4 do PRD (embora o modelo já suporte os campos).
- As queries pendentes de entrada já foram geradas e vinculadas em `search_queries` pela Etapa 2 (`001-automated-query-storage`).
- O provedor de busca inicial será Google Custom Search via HTTP atrás da interface `SearchProvider` (conforme Constituição Princípio III), enquanto testes automatizados usarão mocks/fakes determinísticos.
