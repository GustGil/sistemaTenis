# Quickstart & Validation Guide: API Backend REST

**Feature**: `003-backend-rest-api` | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/003-backend-rest-api/spec.md)

## Pré-requisitos
1. Go `1.25.1+`.
2. Variáveis de ambiente no `.env`: `MONGOSTRING`, `JWT_SECRET`, `API_PORT` (padrão `8080`), `COOKIE_SECURE` (`false` em HTTP local, `true` em produção).

## Validação Automatizada
```powershell
# Testes unitários dos handlers Gin, middlewares JWT, serviço auth, pipeline controller e comparador (sem banco externo)
go test -count=1 -v ./internal/api/... ./internal/auth/... ./internal/pipeline/... ./internal/care/...

# Suíte completa do repositório
go build ./...
go test -count=1 -v ./...
```

## Execução do Servidor API
```powershell
go run ./cmd/api
```
