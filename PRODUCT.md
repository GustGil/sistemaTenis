# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Atletas e entusiastas técnicos de calçados esportivos que avaliam métricas objetivas (espuma, altura de entressola, aderência, conforto, peso e durabilidade) antes de escolher um tênis.
Audiência operacional secundária: administradores do sistema que monitoram e controlam o pipeline de coleta, validação, rating e vetorização em tempo real.

## Product Purpose

O **Trainki** é uma plataforma web especializada em calçados esportivos que estrutura, padroniza e pontua (`0–100`) dados técnicos dispersos sobre tênis, permitindo comparar modelos lado a lado, filtrar por métricas técnicas reais, consultar recomendações conversacionais fundamentadas por IA (RAG) e acompanhar o pipeline de ingestão de dados.

## Positioning

Diferente de lojas genéricas ou reviews subjetivos em escalas incompatíveis, o Trainki combina um pipeline agêntico de extração e validação técnica com notas normalizadas em inteiros `0–100`, glossário técnico de materiais/tecnologias (`technology_glossary`) e busca semântica vetorial (`768` dimensões) no MongoDB Atlas Vector Search — recomendando apenas modelos reais e verificados do catálogo.

## Operating Context

- **Superfícies do usuário final (a construir em `web/SistemaTenis/`)**: Landing Page / Home de apresentação, Catálogo com busca e filtros combinados (marca, categoria, faixa de preço e ratings `0–100`), página de Detalhes do Tênis (dimensões em mm, especificações por parte e ratings), Comparador lado a lado e Chat de Recomendação com IA (RAG). Módulo de Cuidados (`care_guides`) permanecerá vazio por enquanto.
- **Superfície operacional existente**: Painel administrativo em tempo real (`PipelineDashboard`) com 6 tabelas por estado (`pending`, `generated queries`, `collecting`, `data fully collected`, `vectorized`, `failed`), controle individual por tênis (pausar/retomar/voltar estágio) e controle global via SSE.

## Capabilities and Constraints

- Backend Go (`cmd/api`) com API REST + SSE já operacional (`auth`, `sneakers`, `sneakers/compare`, `chat/recommendations`, `care-guides`, `pipeline/*`).
- Autenticação por cookie JWT `HttpOnly` (`SameSite=Lax`); Chat RAG exige usuário autenticado (`user` ou `admin`); controle do pipeline exige perfil `admin`.
- Ratings normalizados estritamente como inteiros `0–100` (`cushioning`, `grip`, `comfort`, `weight`, `durability`).
- Chat RAG opera exclusivamente sobre tênis em status `"vectorized"` sem inventar IDs ou métricas fora do contexto recuperado.
- Stack frontend já estabelecida em `web/SistemaTenis/`: React 19, Vite 8 e TailwindCSS v4.

## Evidence on Hand

- Especificação consolidada do produto em `docs/PRD.md`.
- Catálogo real em processamento no MongoDB (`SneakerDB`), com modelos já vetorizados (`"vectorized"`) e glossário técnico curado (`technology_glossary`).
- Ausência intencional nesta etapa: conteúdo populado na coleção `care_guides` (mantido vazio por decisão do operador).

## Product Principles

1. **Precisão técnica verificável**: métricas em milímetros e pontuações inteiras `0–100` prevalecem sobre adjetivos vagos.
2. **Transparência e zero alucinação**: recomendações da IA devem ser rastreáveis aos dados reais e tecnologias do catálogo.
3. **Controle operacional granular**: operadores podem pausar, retomar ou reverter qualquer modelo individualmente sem interromper o catálogo.
4. **Simplicidade e velocidade**: fluxos diretos do catálogo ao comparador, detalhe técnico e recomendação assistida.
