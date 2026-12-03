# Trainki (Sistema Tênis)

**Trainki** is an AI-powered athletic sneaker intelligence platform for discovering, analyzing, comparing, and recommending running and sports footwear. It combines a 5-stage automated data ingestion and scoring pipeline with a MongoDB Atlas Vector Search RAG (Retrieval-Augmented Generation) concierge.

---

## Key Features

- **Sneaker Catalog & Multi-Filter Search**: Browse footwear filtered by category/modality, brand, price range (`price_cents`), and normalized `0–100` lab ratings (`cushioning`, `grip`, `comfort`, `weight`, `durability`).
- **Technical X-Ray & Lab Ratings**: Inspect midsole/outsole/upper materials, physical dimensions (mm), source evidence snippets, and integer `0–100` performance scores.
- **Comparison Arena**: Compare up to 4 sneakers side by side across ratings, specs, and pricing.
- **AI Biomechanics Concierge (RAG Chat)**: Natural-language sneaker recommendations powered by `768`-dimensional Gemini embeddings, MongoDB Atlas `$vectorSearch` over both `shoe` (`idx_shoe_embedding`) and `technology_glossary` (`idx_glossary_embedding`), structured LLM synthesis, and `Idempotency-Key` request deduplication.
- **5-Stage Automated Pipeline & Admin Dashboard (`/admin`)**:
  1. **Discovery**: Finds new sneaker models via web search + LLM curation.
  2. **Query Generation**: Generates structured search queries per sneaker.
  3. **Agentic Collector**: Fetches and extracts technical specs and evidence snippets.
  4. **Validation & Rating**: Validates semantic cohesion and computes `0–100` integer ratings (with human verification support).
  5. **Vectorization & Glossary Sync**: Generates `768d` cosine embeddings idempotently via content hashing.
  - Real-time pipeline telemetry via **Server-Sent Events (SSE)**, plus idempotent `start`, `stop`, `pause`, `resume`, and `rollback` controls.
- **Sneaker Care Guides**: Material-segmented cleaning and storage instructions (`/api/v1/care-guides`).
- **Authentication & RBAC**: JWT stored in `HttpOnly`, `SameSite=Lax` cookies with `user` and `admin` roles and IP rate limiting.

---

## Tech Stack

| Layer | Technologies |
| --- | --- |
| **Backend & API** | Go `1.26`, Gin, `golang-jwt/jwt/v5`, `godotenv` |
| **Database & Vector Search** | MongoDB (`mongo-driver/v2`), MongoDB Atlas Vector Search (`cosine`, `768` dimensions) |
| **AI & Search** | Google Gemini (`google.golang.org/genai`) for structured outputs & embeddings; Serper / Google Custom Search |
| **Crawler & Scraper** | `colly`, `goquery` |
| **Frontend** | React `19`, Vite `8`, Tailwind CSS `4`, Motion, `oxlint` |
| **Infrastructure & Observability** | Docker, Docker Compose, Nginx, Prometheus, Grafana |

---

## Repository Structure

```text
.
├── cmd/
│   ├── api/              # Main HTTP API server, SSE orchestrator & SPA host
│   ├── basicCollector/   # Standalone Stage 1/crawler worker
│   ├── collector/        # Standalone Stage 3 agentic collector worker
│   ├── searchAgent/      # Standalone Stage 2 query generation worker
│   ├── validator/        # Standalone Stage 4 validation & rating worker
│   ├── vectorizer/       # Standalone Stage 5 vectorization & glossary worker
│   └── databaseTest/     # Database connectivity check utility
├── internal/
│   ├── api/              # Gin router, middleware (JWT, RBAC, rate limit) & HTTP handlers
│   ├── auth/             # User repository & JWT auth service
│   ├── care/             # Care guides domain & repository
│   ├── collector/        # Web fetching & LLM extraction/evaluation
│   ├── crawler/          # URL normalization & crawling
│   ├── discovery/        # Automated sneaker discovery
│   ├── glossary/         # Curated footwear technology glossary
│   ├── llm/              # GeminiProvider & LLM interfaces
│   ├── models/           # Domain entities, statuses, ratings & embedding validation
│   ├── pipeline/         # Idempotent pipeline controller & SSE broadcaster
│   ├── product/          # MongoDB shoe repository, CRUD & $vectorSearch
│   ├── queryGenerator/   # Search query generation & pipeline events
│   ├── queryStorage/     # Search query persistence
│   ├── rag/              # RAG recommendation service with idempotency & fallback
│   ├── scraper/          # HTML scraping utilities
│   ├── search/           # SearchProvider implementations (Serper, Google CSE)
│   ├── validator/        # Validation & rating worker pool
│   └── vectorizer/       # Vectorization worker pool & Atlas index definitions
├── repository/           # MongoDB client connection management
├── web/SistemaTenis/     # React + Vite frontend application
├── specs/                # Feature specifications, plans, and API contracts
├── docker-compose.yml    # API, Web (Nginx), optional workers, Prometheus & Grafana
└── Dockerfile            # Multi-stage Go build for API and CLI workers
```

---

## Getting Started

### Prerequisites

- **Go** `1.26+`
- **Node.js** `20+` and `npm`
- **MongoDB / MongoDB Atlas** cluster (Atlas Vector Search with `idx_shoe_embedding` and `idx_glossary_embedding`, `768` dimensions, `cosine` similarity)
- **Google Gemini API Key** (`GEMINI_API_KEY`)
- **Search API Key** (`SERPER_API_KEY` or `GOOGLE_CSE_API_KEY` + `GOOGLE_CSE_CX`) for Stage 1/3 web collection

### 1. Configure Environment Variables

Copy `.env.example` to `.env` and fill in your credentials:

```bash
cp .env.example .env
```

Key variables:

- `MONGOSTRING`: MongoDB connection string.
- `JWT_SECRET`: Secret key (32+ bytes recommended) for signing JWT cookies.
- `COOKIE_SECURE`: Set to `false` on `http://localhost`, `true` in HTTPS production.
- `ADMIN_EMAIL` / `ADMIN_PASSWORD`: Initial admin account bootstrapped on startup (password >= 8 chars).
- `GEMINI_API_KEY`, `GEMINI_MODEL`, `GEMINI_EMBEDDING_MODEL`: Gemini generation and embedding models.
- `SERPER_API_KEY` (or `GOOGLE_CSE_API_KEY` / `GOOGLE_CSE_CX`): Web search provider for the collector.

### 2. Run Locally (Development)

**Backend API:**

```bash
go run ./cmd/api
```

The API server starts on `http://localhost:8080` by default (`API_PORT`).

**Frontend Web:**

```bash
cd web/SistemaTenis
npm install
npm run dev
```

### 3. Run with Docker Compose

Build and start the API, Nginx frontend, Prometheus, and Grafana:

```bash
docker compose up --build
```

- **Web App**: `http://localhost:3000`
- **API Health**: `http://localhost:8080/health`

To run individual pipeline stage workers on demand:

```bash
docker compose --profile workers run --rm collector
docker compose --profile workers run --rm validator
docker compose --profile workers run --rm vectorizer
```

---

## API Endpoints Overview

Base path: `/api/v1` (plus `GET /health`).

| Group | Method & Path | Access | Description |
| --- | --- | --- | --- |
| **Health** | `GET /health` | Public | MongoDB ping & service health |
| **Auth** | `POST /auth/register`, `POST /auth/login`, `POST /auth/logout` | Public | Cookie-based JWT authentication |
| **Auth** | `GET /auth/me` | Authenticated | Current user profile |
| **Sneakers** | `GET /sneakers`, `GET /sneakers/modalities`, `GET /sneakers/:id` | Public | Catalog listing, filters & detail |
| **Compare** | `GET /sneakers/compare`, `POST /sneakers/compare` | Public | Side-by-side comparison |
| **Sneakers Admin** | `POST /sneakers`, `PUT /sneakers/:id`, `DELETE /sneakers/:id` | Admin | Catalog CRUD |
| **Care Guides** | `GET /care-guides` | Public | Material care instructions |
| **RAG Chat** | `POST /chat/recommendations` | Authenticated | Natural-language RAG recommendations (supports `Idempotency-Key`) |
| **RAG Chat** | `POST /chat/turns/:turnId/feedback` | Authenticated | Submit feedback for a recommendation turn |
| **Pipeline** | `POST /pipeline/start`, `POST /pipeline/stop`, `POST /pipeline/discover` | Admin | Idempotent pipeline control & discovery |
| **Pipeline** | `GET /pipeline/status`, `GET /pipeline/events`, `GET /pipeline/sneakers` | Admin | Status, SSE stream & pipeline board |
| **Pipeline Item** | `POST /pipeline/sneakers/:id/pause`, `resume`, `rollback` | Admin | Per-sneaker pipeline state control |
| **Verification** | `GET /pipeline/human-verification`, `POST .../approve`, `reject` | Admin | Human-in-the-loop verification |
| **Admin** | `GET/PUT /admin/settings`, `GET /admin/chat-audits`, `GET /admin/observability` | Admin | Runtime settings, chat audits & metrics |

---

## Running Tests

**Backend (Go):**

```bash
go test ./...
```

**Frontend (Node test runner, linter, and production build):**

```bash
cd web/SistemaTenis
npm test
npm run lint
npm run build
```
