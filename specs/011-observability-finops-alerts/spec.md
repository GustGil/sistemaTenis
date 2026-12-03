# Feature Specification: Observabilidade, FinOps e Alertas com Prometheus & Grafana

**Feature Branch**: `011-observability-finops-alerts`  
**Created**: 2026-12-03  
**Status**: Draft  
**Input**: User description: "Implementar camada completa de observabilidade, telemetria de IA (FinOps), monitoramento de governança de dados e alertas proativos na plataforma TRAINKI® utilizando Prometheus e Grafana."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Coleta Segura de Métricas da API, RAG e FinOps (Priority: P1)

Como operador de plataforma e SRE, quero que a API exponha um endpoint de métricas protegido por autenticação básica contendo saúde HTTP (RPS, erros 4xx/5xx, latência), tempos por etapa do RAG, aderência das recomendações, acionamentos de guardrail, feedback dos usuários, consumo de tokens e custo estimado em USD por modelo, para monitorar confiabilidade e custos de IA em tempo real sem expor dados de infraestrutura publicamente.

**Why this priority**: Sem a instrumentação e exposição segura das métricas no backend, nenhum dashboard, cálculo de FinOps ou regra de alerta pode funcionar; além disso, habilita coleta imediata tanto local quanto remota (Grafana Cloud em produção).

**Independent Test**: Pode ser testada isoladamente requisitando `GET /metrics` sem credenciais (retornando `401 Unauthorized`), requisitando com credenciais válidas (`200 OK` com métricas `trainki_*` e runtime Go) e disparando uma conversa no chat + feedback para verificar o incremento imediato dos respectivos contadores e histogramas.

**Acceptance Scenarios**:

1. **Given** a API em execução com credenciais configuradas para métricas, **When** um cliente acessa `GET /metrics` sem autenticação básica ou com credenciais inválidas, **Then** o sistema responde `401 Unauthorized` sem vazar métricas.
2. **Given** credenciais válidas no header `Authorization: Basic ...`, **When** o coletor acessa `GET /metrics`, **Then** o sistema responde `200 OK` expondo métricas padrão de runtime (Go/processo) e as métricas customizadas `trainki_http_*`, `trainki_rag_*`, `trainki_chat_*` e `trainki_llm_*`.
3. **Given** uma requisição de recomendação no chat concluída (incluindo feedback positivo ou negativo), **When** o endpoint `/metrics` é consultado em seguida, **Then** os histogramas de duração por etapa do RAG, aderência, contadores de tokens (`prompt`/`completion`), custo estimado em USD e feedback aparecem incrementados.

---

### User Story 2 - Telemetria do Pipeline de Coleta (Scraper) e Demanda por Modalidade (Priority: P2)

Como gestor de catálogo e dados, quero que o pipeline de coleta/validação registre o volume de itens por destino (`AUTO_VALIDATED`, `HUMAN_VERIFICATION`, `REJECTED`), a duração e erros por fonte externa, e que o catálogo registre buscas por modalidade esportiva, para medir a autonomia do pipeline e identificar lacunas entre demanda dos usuários e cobertura do acervo.

**Why this priority**: Conecta a operação do scraper e a fila de verificação humana diretamente à demanda real do catálogo, permitindo priorizar novas fontes e detectar quebras de raspagem rapidamente.

**Independent Test**: Pode ser testada executando uma busca por modalidade no catálogo e um ciclo simulado do coletor/validador (com sucesso, retenção humana e erro externo) e conferindo no `/metrics` os incrementos em `trainki_modality_searches_total`, `trainki_scraper_items_total`, `trainki_scraper_duration_seconds` e `trainki_scraper_errors_total`.

**Acceptance Scenarios**:

1. **Given** uma busca filtrada por modalidade no catálogo (ex.: `road_running`, `basketball`, `trail_running`), **When** a listagem é processada, **Then** `trainki_modality_searches_total` é incrementado para a respectiva modalidade.
2. **Given** a execução do coletor/validador sobre um tênis, **When** o item é validado automaticamente, retido em `HUMAN_VERIFICATION` ou rejeitado, **Then** `trainki_scraper_items_total` registra o status correspondente e a fonte, enquanto `trainki_scraper_duration_seconds` registra a duração da raspagem.
3. **Given** uma falha ou timeout ao raspar uma fonte externa, **When** o erro é tratado pelo coletor, **Then** `trainki_scraper_errors_total` é incrementado com a fonte e o tipo de erro (`timeout`, `http_error`, `parse_error`, etc.).

---

### User Story 3 - Stack Docker + Dashboards Executivos Provisionados (Priority: P3)

Como operador da plataforma, quero subir Prometheus e Grafana via Docker Compose com provisionamento automático de datasource e 4 dashboards versionados (FinOps & Saúde do RAG, Governança da Coleta, Demanda vs. Lacunas do Catálogo, e SRE & Infraestrutura Go) com semáforos visuais e linhas de threshold, para visualizar toda a operação imediatamente sem configuração manual.

**Why this priority**: Transforma as métricas brutas em visão executiva e operacional pronta para uso desde a primeira inicialização do ambiente containerizado.

**Independent Test**: Pode ser testada executando `docker compose up` e acessando a interface do Grafana para confirmar o datasource Prometheus saudável e os 4 dashboards pré-carregados com filtros dinâmicos, semáforos (Verde/Amarelo/Vermelho) e linhas de threshold.

**Acceptance Scenarios**:

1. **Given** o ambiente configurado com as variáveis de métricas, **When** o operador executa `docker compose up`, **Then** os serviços Prometheus e Grafana sobem na mesma rede interna da API e o Prometheus coleta `/metrics` a cada 15 segundos usando autenticação básica.
2. **Given** o Grafana inicializado, **When** o operador abre a seção de dashboards, **Then** os 4 dashboards estão provisionados automaticamente com filtros de janela de tempo, modalidade e status, semáforos visuais (Verde/Amarelo/Vermelho) e linhas de threshold nos gráficos de SLA e scraper.

---

### User Story 4 - Alertas Automáticos Proativos (Priority: P4)

Como responsável por SRE e orçamento, quero que 4 regras de alerta avaliadas continuamente (Quebra de Scraper, Degradação de Latência do Chat, Orçamento FinOps Diário e Pico de Bloqueio por Guardrail) sejam provisionadas no Grafana com suporte a notificação externa (Webhook/Slack/Discord/E-mail), para agir antes que falhas ou custos excessivos impactem os usuários.

**Why this priority**: Garante detecção proativa de degradações silenciosas, quebras de scrapers externos e estouros de orçamento de LLM.

**Independent Test**: Pode ser testada validando os arquivos de provisionamento de alertas carregados no Grafana e simulando/verificando as expressões PromQL das 4 regras (proporção de `HUMAN_VERIFICATION > 30%`, P95 do chat > 5s por 5m, custo 24h > teto configurado, aumento > 50% em bloqueios por guardrail em 30m).

**Acceptance Scenarios**:

1. **Given** as regras de alerta provisionadas no Grafana, **When** a proporção de itens em `HUMAN_VERIFICATION` excede `30%` em 1h, ou a latência P95 do chat excede `5s` por `5m`, ou o custo de LLM em 24h excede o teto diário configurado, ou bloqueios por guardrail sobem mais de `50%` em 30m, **Then** a respectiva regra entra em estado de alerta e dispara notificação pelo canal configurado.

---

### Edge Cases

- **Credenciais de métricas ausentes**: Se `METRICS_BASIC_AUTH_USER` ou `METRICS_BASIC_AUTH_PASS` não estiverem configuradas, `GET /metrics` deve falhar fechado retornando `401 Unauthorized` uniformemente, evitando qualquer exposição pública de métricas.
- **Overhead de instrumentação**: A coleta de métricas HTTP e de RAG em memória não pode bloquear requisições ou introduzir latência perceptível nas rotas da API; rótulos (`route`) devem usar o padrão parametrizado da rota (ex.: `/api/v1/sneakers/:id`) e nunca URLs cruas com IDs para evitar explosão de cardinalidade.
- **Modelo de LLM desconhecido na tabela de preços FinOps**: Caso um modelo de fallback ou customizado não esteja explicitamente mapeado na tabela de preços, o cálculo de custo deve usar uma tarifa padrão segura ou `0` e registrar os tokens normalmente sem falhar a resposta ao usuário.
- **Falha no envio de notificações externas em ambiente local**: Caso nenhum webhook/e-mail real esteja configurado localmente, o Grafana deve iniciar normalmente com o contact point padrão/configurável via variável de ambiente sem impedir o carregamento dos dashboards e das regras de alerta.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: O sistema MUST disponibilizar um pacote dedicado de métricas (`internal/metrics`) com registro explícito das métricas customizadas `trainki_*` e dos coletores padrão de runtime Go e processo.
- **FR-002**: O sistema MUST expor o endpoint `GET /metrics` protegido por HTTP Basic Auth (`METRICS_BASIC_AUTH_USER` e `METRICS_BASIC_AUTH_PASS`), retornando `401 Unauthorized` para requisições sem credenciais válidas e preservando compatibilidade com todas as rotas existentes da API (`/api/v1/*` e `/health`).
- **FR-003**: O sistema MUST interceptar globalmente as requisições HTTP da API (com rotas normalizadas por template para evitar alta cardinalidade) registrando `trainki_http_requests_total` (`method`, `route`, `status_code`) e `trainki_http_request_duration_seconds` (`method`, `route`).
- **FR-004**: O motor de recomendação e chat MUST instrumentar:
  - `trainki_rag_stage_duration_seconds` (`stage`: `query_rewrite`, `vector_search`, `rerank`, `llm_generation`);
  - `trainki_rag_adherence_percentage` (buckets `50, 60, 70, 78, 85, 90, 95, 100`);
  - `trainki_chat_guardrail_triggers_total` (`reason`);
  - `trainki_chat_feedback_total` (`feedback`: `POSITIVE`, `NEGATIVE`).
- **FR-005**: O provedor de LLM MUST instrumentar `trainki_llm_tokens_total` (`model`, `token_type`: `prompt`/`completion`) e `trainki_llm_estimated_cost_usd_total` (`model`) usando tabela de preços configurada por modelo.
- **FR-006**: O pipeline de coleta/validação e o catálogo MUST instrumentar:
  - `trainki_scraper_items_total` (`status`: `AUTO_VALIDATED`, `HUMAN_VERIFICATION`, `REJECTED`; `source`);
  - `trainki_scraper_duration_seconds` (`source`);
  - `trainki_scraper_errors_total` (`source`, `error_type`);
  - `trainki_modality_searches_total` (`modality`).
- **FR-007**: A infraestrutura local em `docker-compose.yml` MUST incluir os serviços `prometheus` e `grafana` com volumes persistentes e rede compartilhada com a API, acompanhados de `docs/observability/prometheus.yml` realizando scrape a cada `15s` em `/metrics` com Basic Auth.
- **FR-008**: O provisionamento em `docs/observability/grafana/provisioning/` e `docs/observability/grafana/dashboards/` MUST carregar automaticamente o datasource Prometheus e os 4 dashboards JSON (1: FinOps & Saúde do RAG; 2: Governança da Coleta; 3: Demanda vs. Lacunas do Catálogo; 4: SRE & Infraestrutura Go), todos com filtros dinâmicos, semáforos visuais (Verde/Amarelo/Vermelho) e linhas de threshold nos gráficos de SLA e saúde do scraper.
- **FR-009**: O provisionamento de alertas em `docs/observability/grafana/provisioning/alerting/` MUST configurar continuamente as 4 regras de alerta (Quebra de Scraper > 30% em `HUMAN_VERIFICATION` em 1h; Latência P95 do chat > 5s por 5m; Orçamento FinOps 24h > teto configurável por variável de ambiente; Pico de Guardrail > 50% em 30m) com contact point configurável para Webhook/Slack/Discord/E-mail.

### Key Entities

- **MetricRegistry**: Registro central de métricas Prometheus (`trainki_*` + coletores Go/Process) responsável por inicialização única e exposição segura em `/metrics`.
- **LLMModelPricing**: Tabela de referência de custo por 1M de tokens de entrada e saída por modelo Gemini para conversão automática de uso em USD.
- **ObservabilityProvisioning**: Conjunto versionado de configuração do Prometheus (`prometheus.yml`), datasources, 4 dashboards JSON e 4 regras de alerta provisionadas no Grafana.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Requisições não autenticadas a `GET /metrics` retornam `401 Unauthorized` em 100% dos casos; requisições autenticadas retornam `200 OK` com todas as 12 famílias de métricas `trainki_*` mais métricas de runtime Go/processo.
- **SC-002**: A execução de uma busca por modalidade, uma consulta no chat com feedback e um ciclo de coleta/validação reflete incremento imediato (100% dos eventos contabilizados) nos contadores e histogramas correspondentes em `/metrics`.
- **SC-003**: A instrumentação de métricas adiciona sobrecarga média inferior a `2 ms` por requisição HTTP e mantém cardinalidade limitada a templates de rota (zero explosão por IDs dinâmicos).
- **SC-004**: `docker compose up` inicializa `prometheus` (target da API com status `UP` e scrape a cada `15s`) e `grafana` com os 4 dashboards provisionados e as 4 regras de alerta carregadas sem qualquer intervenção manual na UI.

## Clarifications

### Session 2026-12-03

- Q: How should `GET /metrics` respond when `METRICS_BASIC_AUTH_USER` or `METRICS_BASIC_AUTH_PASS` are not set in the environment? → A: Always return `401 Unauthorized` (fail closed uniformly whenever credentials are missing or invalid).
- Q: How should the `source` label be populated on `trainki_scraper_*` metrics to prevent Prometheus cardinality explosion? → A: Normalize `source` to the lowercase domain/host without `www.` (falling back to `unknown`).
- Q: What default daily FinOps USD budget threshold and primary alert contact point should be provisioned in Grafana? → A: `$5.00 USD/day` (`FINOPS_DAILY_BUDGET_USD=5.0`), `5.80` BRL/USD (`USD_BRL_RATE=5.80`), and configurable Webhook contact point (`ALERT_WEBHOOK_URL`).

## Assumptions

- As rotas reais da API seguem o prefixo versionado existente (`/api/v1/chat/*`, `/api/v1/sneakers/*`, `/api/v1/admin/*`, `/api/v1/pipeline/*`), portanto o middleware HTTP e os painéis/alertas do Grafana usarão os templates de rota reais (ex.: `/api/v1/chat/recommendations`) preservando integralmente os contratos públicos atuais.
- Os labels de feedback no Prometheus (`POSITIVE` / `NEGATIVE`) são mapeados diretamente a partir dos valores persistidos pela API (`useful` → `POSITIVE`, `not_useful` → `NEGATIVE`).
- O endpoint `/metrics` protegido por Basic Auth é compatível tanto com o Prometheus local no `docker-compose.yml` quanto com scrape remoto via HTTPS em produção (ex.: Render + Grafana Cloud).
- O teto diário de orçamento FinOps (padrão `FINOPS_DAILY_BUDGET_USD=5.0`), a taxa de conversão para exibição em reais (`USD_BRL_RATE=5.80`) e o endpoint de notificação dos alertas (`ALERT_WEBHOOK_URL`, com fallback seguro em ambiente local) serão parametrizados por variáveis de ambiente.
