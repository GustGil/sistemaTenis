# Quickstart Validation Guide: 010-rag-modalities-admin-evolution

**Spec**: [spec.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/010-rag-modalities-admin-evolution/spec.md) | **Data Model**: [data-model.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/010-rag-modalities-admin-evolution/data-model.md) | **Contracts**: [api-v1.md](file:///c:/Desenvolvimento/PESSOAL/Sistema%20Tenis/specs/010-rag-modalities-admin-evolution/contracts/api-v1.md)

## 1. Pré-requisitos
- Variáveis configuradas no `.env` (`MONGO_URI`, `JWT_SECRET`, `GEMINI_API_KEY`, `SERPER_API_KEY` ou `GOOGLE_CSE_*`).
- API Go rodando na porta `8080` (`go run ./cmd/api`) e Frontend Vite (`npm --prefix "web\SistemaTenis" run dev`).

## 2. Verificações Automatizadas
```powershell
# Backend Go (testes unitários e de contrato)
go test ./...

# Frontend (lint, unitários e build de produção)
npm --prefix "web\SistemaTenis" run lint
npm --prefix "web\SistemaTenis" test
npm --prefix "web\SistemaTenis" run build
```

## 3. Cenários de Validação Ponta a Ponta
1. **Modalidades & Ficha Rica (`RF01`, `RF03`)**:
   - Abrir o Mural (`/sneakers`), selecionar uma modalidade na barra de modalidades e confirmar atualização dos cards e contadores via `GET /api/v1/sneakers/modalities` e `GET /api/v1/sneakers?modality=...`.
   - Abrir um tênis e validar badges de modalidade, descrição editorial/técnica e seção *"Atletas que usam este modelo"*.
2. **Comparador (`RF04`)**:
   - Selecionar 2 modelos e abrir `/compare`; confirmar layout lado a lado, selo *"Melhor Escolha"*, vencedor por atributo, bloco *"Tênis ideal para..."* e pares sugeridos.
3. **Verificação Humana (`RF02`)**:
   - No `/admin`, abrir a aba **Verificação Humana**, editar/aprovar um item retido (`HUMAN_VERIFICATION`) e verificar sua entrada na vetorização; reprovar outro item e verificar retorno à fila de coleta.
4. **Guardrails em Tempo Real + Chat RAG + Raio-X Admin + Auditoria (`RF05`–`RF10`)**:
   - No `/admin`, alterar o slider de rigor (`similarity_threshold`) e adicionar regra comercial; no `/chat`, enviar pedido vago (validar 1 rodada de qualificação), responder e validar cardinalidade dinâmica (`1`/`2`/`3` tênis), `%` de aderência, fontes e botões *Útil*/*Não útil*.
   - Como admin no `/chat`, confirmar exibição da aba lateral direita com chunks e latências (`ms`); como usuário comum, confirmar que a aba não aparece.
   - No `/admin`, abrir **Auditoria de Conversas**, testar os 5 filtros e inspecionar histórico, chunks/scores, tokens e latência.
