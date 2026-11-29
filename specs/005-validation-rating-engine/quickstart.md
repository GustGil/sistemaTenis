# Quickstart & Validation Guide: Etapa 4 (Validação & Rating)

**Feature**: `005-validation-rating-engine` | **Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/005-validation-rating-engine/spec.md)

## Validação Automatizada (Sem Rede Externa)
```powershell
go test -count=1 -v ./internal/validator/... ./internal/llm/...
go build ./...
go test -count=1 -v ./...
```

## Execução CLI (Etapa 4)
```powershell
go run ./cmd/validator
```
