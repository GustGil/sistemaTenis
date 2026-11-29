# Quickstart: Chat de Recomendação com IA (RAG)

**Feature**: `008-rag-recommendation-chat`

## 1. Executar Suíte Unitária da Seção 3.4
```powershell
go test -count=1 -v ./internal/rag ./internal/llm ./internal/product ./internal/api/handlers
```

## 2. Testar via HTTP (após login em `/api/v1/auth/login`)
```powershell
curl -X POST http://localhost:8080/api/v1/chat/recommendations `
  -H "Content-Type: application/json" `
  -b cookies.txt `
  -d '{"message":"quero um tênis leve com bom amortecimento para corrida longa","top_k":5}'
```
