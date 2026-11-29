# Quickstart: Dashboard de Controle e Tabelas por Estado

**Feature**: `007-pipeline-control-dashboard`

## 1. Backend API + SSE
```powershell
go test -count=1 ./internal/product ./internal/pipeline ./internal/api/handlers
go run ./cmd/api
```

## 2. Frontend React + TailwindCSS
```powershell
cd web\SistemaTenis
npm install
npm run dev
```
Acesse `http://localhost:5173`, autentique-se como usuário `admin` e opere as **6 tabelas por estado** com controle global (`Iniciar` / `Parar processo completo`) e granular por tênis (`Parar processo`, `Retomar`, `Voltar processo`).
