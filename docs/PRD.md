# PRD — Trainki: Sistema Inteligente de Recomendação e Cuidados de Tênis Esportivos

**Versão:** 1.0

**Status:** Especificação Consolidada

**Foco Técnico:** Arquitetura de Backend (Golang), Pipeline Agêntico de Dados e Banco de Dados Vetorial (MongoDB Atlas Vector Search)

---

## 1. Visão Geral do Produto

O **Trainki** é uma plataforma web especializada em calçados esportivos projetada para auxiliar usuários na escolha do modelo ideal para o seu perfil e nos cuidados adequados com cada tipo de material.

O sistema resolve um problema central do mercado: a ausência de uma base de dados estruturada, padronizada e confiável sobre as tecnologias aplicadas aos tênis esportivos. Para superar isso, o Trainki combina um pipeline automatizado de coleta e enriquecimento de dados orientado por IA (Golang + Gemini) com uma arquitetura RAG baseada em **MongoDB Atlas Vector Search**, alimentando ferramentas de comparação técnica, busca filtrada e recomendação conversacional.

---

## 2. Arquitetura Geral e Stack Tecnológica

| Camada | Tecnologia | Responsabilidade Principal |
| --- | --- | --- |
| **Backend & Pipeline** | Golang (`colly`, `goquery`) | API REST/WebSocket, Crawler, Scraper, Orquestração do Collector, Validação e Integração com LLMs |
| **Frontend** | React.js + TailwindCSS | Interface do usuário (comparador, filtros, chat IA, guias de cuidado) e Dashboard de controle em tempo real |
| **Banco Documental** | MongoDB | Armazenamento de produtos, queries geradas, usuários, conteúdos de cuidado e estados do pipeline |
| **Banco Vetorial (RAG)** | MongoDB Atlas Vector Search | Armazenamento e busca semântica do glossário de tecnologias e vetores de recomendação |
| **LLM & Embeddings** | Google Gemini (Pro) + Gemini Embeddings | Geração de queries, extração estruturada, autoavaliação agêntica, normalização de ratings, chat RAG e vetorização |
| **Search API** | Google Custom Search *(intercambiável)* | Execução das buscas web via HTTP no Collector (implementado via interface em Go para permitir troca futura de provedor) |
| **Infraestrutura** | Docker | Containerização dos serviços de backend, frontend e workers

 |

---

## 3. Arquitetura de Backend

O backend em **Golang** é dividido em três grandes domínios: o **Pipeline de Ingestão e Enriquecimento de Dados**, o **Motor de Controle em Tempo Real (Dashboard)** e a **API Web de Consumo e Recomendação**.

### 3.1. Máquina de Estados do Produto (Ciclo de Vida)

Cada tênis cadastrado no MongoDB transita por uma máquina de estados rigorosa que controla o avanço (e eventuais *rollbacks*) no pipeline:

1. **`pending`**: Produto capturado pelo Scraper básico (nome, categoria, preço), aguardando geração de queries de pesquisa.


2. **`generated queries`**: A IA já gerou e persistiu no MongoDB as variações de queries de busca para o modelo.
3. **`collecting`**: O Collector está ativamente buscando fontes, baixando páginas e extraindo dados técnicos.
4. **`data fully collected`**: Todos os atributos técnicos foram extraídos, validados quanto à coesão/schema e pontuados (ratings).
5. **`vectorized`**: Os dados e tecnologias do tênis foram vetorizados via **Gemini Embeddings** e indexados no **MongoDB Atlas Vector Search**, estando prontos para o motor de recomendação.

---

### 3.2. Pipeline de Coleta, Tratamento e Enriquecimento de Dados

#### Etapa 1: Extração Básica (Site da Marca)

* **Crawler:** Parte de uma `startURL`, varre os hiperlinks da página e classifica cada URL como *navegação* (visita recursivamente) ou *produto* (encaminha para a fila do Scraper).


* **Scraper:** Recebe as URLs de produtos, realiza o parsing do HTML para extrair **nome**, **categoria** e **preço**, mapeia os dados em uma `struct` Go e persiste no MongoDB com status `"pending"`.



#### Etapa 2: Geração de Queries (Query Expansion via Gemini)

* O backend lê os produtos em status `"pending"` e monta um prompt direcionado ao **Gemini**.
* O modelo gera múltiplas variações de queries de pesquisa focadas em fontes confiáveis e atributos técnicos (amortecimento, aderência/grip, materiais, dimensões, reviews).
* As queries geradas são salvas no MongoDB vinculadas ao produto, atualizando o status para `"generated queries"`.



#### Etapa 3: Collector Agêntico e Extração Estruturada

* O módulo **Collector** altera o status do produto para `"collecting"` e executa um **loop agêntico** controlado em Go:
1. **Busca Web (Search Adapter):** Envia as queries armazenadas para a **Google Custom Search API** via HTTP. *Requisito de arquitetura:* o cliente de busca deve ser abstraído atrás de uma `interface` em Go (ex.: `SearchProvider`) para permitir substituição imediata por outro provedor (SerpAPI, Bing, etc.) caso o desempenho não seja satisfatório.
2. **Download e Limpeza:** O código em Go (`colly`/`goquery`) acessa as URLs retornadas, baixa o HTML e extrai o texto limpo.


3. **Extração Estruturada (Structured Output):** O texto limpo é enviado ao **Gemini** com schema JSON estrito para extração de todos os atributos técnicos do tênis.
4. **Descarte de Dados Brutos:** Imediatamente após a extração bem-sucedida, o HTML e o texto bruto são descartados (não são persistidos em banco).
5. **Autoavaliação e Rollback (Agentic Loop):** Um avaliador baseado no **Gemini** inspeciona os dados extraídos frente às fontes coletadas. Caso identifique lacunas críticas, inconsistências ou baixa qualidade, o agente tem autonomia para acionar um **rollback** para uma etapa anterior (ex.: voltar para geração de novas queries ou refazer a coleta em outras fontes).



#### Etapa 4: Validação de Estrutura e Sistema de Rating

* **Teste de Estrutura e Coesão:** Camada de validação determinística (schema Go/JSON) combinada com checagem semântica para garantir que os dados respeitem o padrão definido e permaneçam fiéis às informações presentes nas fontes, sem alucinações.
* **Motor de Rating (Normalização Interpretativa):** Como diferentes reviews utilizam escalas distintas, o sistema utiliza o **Gemini** para interpretar as avaliações coletadas, traçar a nota mínima e máxima da escala de origem e normalizar cada atributo técnico dentro de uma escala padronizada única do Trainki.
* Após aprovação na validação e atribuição dos ratings, o status passa para `"data fully collected"`.

#### Etapa 5: Vetorização

* Os dados consolidados e suas tecnologias associadas são convertidos em vetores pelo modelo **Gemini Embeddings** e indexados no **MongoDB Atlas Vector Search**, atualizando o status final para `"vectorized"`.

---

### 3.3. Orquestração e Dashboard de Controle em Tempo Real

Para gerenciar o pipeline sem depender exclusivamente de execuções cegas em background, o backend exporá uma camada de controle e monitoramento em tempo real (via **WebSockets** ou **Server-Sent Events — SSE**):

* **Visibilidade por Tênis:** Exibe em tempo real em qual estado (`pending`, `generated queries`, `collecting`, `data fully collected`, `vectorized`) cada modelo se encontra, além de registrar eventos de *rollback* acionados pelo agente.
* **Controles Operacionais:** Endpoints dedicados para **iniciar**, **pausar/parar** o processamento do pipeline (globalmente ou por lote/produto), utilizando gerenciamento de contexto (`context.Context`) e goroutines seguras em Go.

---

### 3.4. API Web e Funcionalidades de Negócio

* **Autenticação e Usuários:** Sistema de cadastro e login de usuários (ex.: JWT + hash de senha com bcrypt/argon2) para acesso personalizado à plataforma.
* **CRUD Genérico:** Operações completas (`CREATE`, `READ`, `UPDATE`, `DELETE`) para gerenciamento de entidades no MongoDB (concluindo a implementação pendente do `DELETE`).


* **Listagem e Busca Filtrada:** Endpoints otimizados com índices no MongoDB suportando filtros combinados por:
* **Marca**
* **Faixa de Preço**
* **Pontuação (Rating) em cada atributo técnico** (ex.: amortecimento mínimo, aderência, durabilidade, conforto, peso).


* **Comparador de Tênis:** Endpoint que recebe dois ou mais IDs de produtos e retorna o comparativo estruturado lado a lado, destacando a pontuação de cada atributo e indicando qual modelo obteve melhor desempenho em cada quesito.
* **Chat de Recomendação com IA (RAG):** Endpoint conversacional onde o usuário descreve em linguagem natural suas preferências e necessidades. O backend gera o embedding da intenção do usuário, consulta o **MongoDB Atlas Vector Search** e envia os candidatos recuperados ao **Gemini** para formular a recomendação fundamentada.
* **Módulo de Cuidados com Tênis:** Endpoints para servir conteúdos estáticos estruturados (guias de lavagem e conservação segmentados por tipo de material do cabedal/solado) e curadoria de links/recomendações de vídeos.

---

## 4. Modelagem de Dados e Banco de Dados Vetorial

### 4.1. MongoDB (Coleções Principais)

#### Coleção `sneakers` (Produtos)

```json
{
  "_id": "ObjectId",
  "status": "pending | generated queries | collecting | data fully collected | vectorized",
  "basic_info": {
    "name": "string",
    "brand": "string",
    "modality": "string",
    "price": "number",
    "colorways": ["string"]
  },
  "dimensions": {
    "length_mm": "number",
    "width_mm": "number",
    "height_mm": "number",
    "foam_height_mm": "number"
  },
  "technical_specs": {
    "cushioning_technology": "string",
    "outsole_pattern": "string (ex: multidirecional, bidirecional, circulos)",
    "materials_by_part": {
      "upper": "string",
      "midsole": "string",
      "outsole": "string",
      "lining": "string"
    }
  },
  "ratings": {
    "cushioning": "number",
    "grip": "number",
    "comfort": "number",
    "weight": "number",
    "durability": "number"
  },
  "search_queries": ["string"],
  "embedding": [0.012, -0.045, "..."],
  "updated_at": "ISODate"
}

```

#### Outras Coleções Previstas

* **`users`**: Credenciais de login, perfil e metadados de autenticação.
* **`care_guides`**: Artigos estáticos, instruções de lavagem por material e lista de vídeos recomendados.
* **`technology_glossary`**: Base estruturada e vetorizada das tecnologias de calçados.

---

### 4.2. Banco de Dados Vetorial (MongoDB Atlas Vector Search)

O **MongoDB Atlas Vector Search** unifica o armazenamento documental e vetorial na mesma infraestrutura, eliminando a complexidade de sincronização entre bancos distintos.

* **Modelo de Embeddings:** `Gemini Embeddings`.
* **Conteúdo Vetorizado (Glossário de Tecnologias):**
* Indexação de um glossário técnico abrangendo **materiais**, **conforto**, **amortecimento**, **aderência (grip)**, **peso** e **durabilidade**.
* Os documentos de tênis em status `"vectorized"` também possuem seus vetores semânticos alinhados a esses atributos para recuperação direta.


* **Fluxo de Recomendação (RAG em Tempo Real):**
1. O usuário envia uma descrição no chat (ex.: *"quero um tênis leve, muito macio para corrida longa e com boa aderência no piso molhado"*).
2. O backend em Go converte a mensagem do usuário em vetor usando **Gemini Embeddings**.
3. O backend executa uma agregação `$vectorSearch` no **MongoDB Atlas Vector Search** cruzando o vetor da consulta com o glossário de tecnologias e os tênis vetorizados (podendo aplicar pré-filtros de preço, marca ou modalidade).
4. Os resultados mais próximos (Top-K) são injetados no contexto do **Gemini**, que gera a resposta final recomendando os modelos mais compatíveis com base nos dados reais do banco.



---

## 5. Requisitos Não-Funcionais e Boas Práticas

* **Desacoplamento de Provedores:** Interfaces em Go para `SearchProvider` (iniciando com Google Custom Search) e `LLMProvider` (Gemini), garantindo facilidade de manutenção e troca.
* **Confiabilidade da Extração:** Uso obrigatório de *Structured Outputs* (JSON Schema) nas chamadas ao Gemini para evitar falhas de parsing e garantir integridade antes da persistência.


* **Privacidade e Armazenamento Enxuto:** Descarte imediato de payloads HTML/texto bruto após a extração, mantendo o banco focado apenas em dados estruturados e vetores.
* **Observabilidade do Pipeline:** Logs estruturados de cada transição de estado e de cada *rollback* executado pelo agente avaliador, refletidos no dashboard em tempo real.

---

## 6. Backlog Técnico Priorizado (Próximos Passos)

| Fase | Entregável | Status |
| --- | --- | --- |
| **Fase 1 (Base)** | Conexão MongoDB, Crawler, Scraper e padronização inicial | Concluído

 |
| **Fase 2 (Core Backend)** | Completar CRUD genérico (`DELETE`), sistema de Login/Auth e endpoints de listagem com filtros (marca, preço, ratings) | Pendente

 |
| **Fase 3 (IA & Collector)** | Integração Gemini (Pro + Embeddings), armazenamento de queries, interface `SearchProvider` (Google Custom Search) e loop agêntico com validação/rollback | Pendente

 |
| **Fase 4 (RAG & Vetorização)** | Configuração de índices no MongoDB Atlas Vector Search, população do glossário de tecnologias e pipeline de vetorização | Pendente

 |
| **Fase 5 (Experiência & Controle)** | Dashboard em tempo real (start/stop e tracking de estados), comparador de tênis, chat RAG e módulo de cuidados | Pendente |

Se quiser, o próximo passo natural é transformarmos este PRD nos **contratos de API (rotas HTTP/WebSocket)** ou na **estrutura de pastas e `structs` em Go** para você começar a implementar. Qual prefere atacar primeiro?