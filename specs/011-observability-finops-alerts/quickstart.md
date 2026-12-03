# Quickstart Validation Guide: 011-observability-finops-alerts

**Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/011-observability-finops-alerts/spec.md) | **Plan**: [plan.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/011-observability-finops-alerts/plan.md) | **Contracts**: [observability-v1.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/011-observability-finops-alerts/contracts/observability-v1.md)

## 1. Pré-requisitos
- Variáveis configuradas no `.env` (`METRICS_BASIC_AUTH_USER`, `METRICS_BASIC_AUTH_PASS`, `FINOPS_DAILY_BUDGET_USD=5.0`, `USD_BRL_RATE=5.80`).
- Docker / Docker Compose instalados para subir Prometheus + Grafana.

## 2. Verificação Automatizada (Go)
```powershell
go test ./...
```

## 3. Validação do Endpoint `/metrics`
1. Sem credenciais: `curl -i http://localhost:8080/metrics` → deve retornar `401 Unauthorized`.
2. Com credenciais: `curl -u "$METRICS_BASIC_AUTH_USER:$METRICS_BASIC_AUTH_PASS" http://localhost:8080/metrics` → deve retornar `200 OK` com `trainki_http_requests_total`, `go_goroutines`, etc.
3. Realizar uma busca por modalidade (`/api/v1/sneakers?modality=road_running`) e uma chamada no `/chat` + feedback e confirmar incremento imediato em `/metrics`.

## 4. Validação Prometheus & Grafana via Docker Compose
```powershell
docker compose up -d --build
```
1. Acessar Prometheus (`http://localhost:9090/targets`) e confirmar target da API `UP` com scrape a cada `15s`.
2. Acessar Grafana (`http://localhost:3001`, login `admin`/`admin`) e verificar:
   - Datasource Prometheus conectado automaticamente.
   - Os 4 dashboards provisionados (*FinOps & Saúde do RAG*, *Governança da Coleta*, *Demanda vs. Lacunas do Catálogo*, *SRE & Infraestrutura Go*) com semáforos Verde/Amarelo/Vermelho e linhas de threshold.
   - As 4 regras de alerta carregadas em **Alerting → Alert rules**.
