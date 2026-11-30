# ==============================================================================
# Stage 1: Build do Frontend React 19 + TailwindCSS v4 (Vite)
# ==============================================================================
FROM node:22-alpine AS frontend-builder

WORKDIR /web

COPY web/SistemaTenis/package.json web/SistemaTenis/package-lock.json ./
RUN npm ci

COPY web/SistemaTenis ./
RUN npm run build

# ==============================================================================
# Stage 2: Compilação dos binários Go (API REST/SSE + Workers das Etapas 1 a 5)
# ==============================================================================
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache ca-certificates tzdata git

WORKDIR /src

# Cache de dependências
COPY go.mod go.sum ./
RUN go mod download

# Código-fonte do backend e workers
COPY cmd ./cmd
COPY internal ./internal
COPY repository ./repository

# Compila binários estáticos enxutos para a API e para cada worker do pipeline
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/basicCollector ./cmd/basicCollector && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/searchAgent ./cmd/searchAgent && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/collector ./cmd/collector && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/validator ./cmd/validator && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/vectorizer ./cmd/vectorizer

# ==============================================================================
# Stage 2: Runtime mínimo e seguro (Alpine + usuário não-root)
# ==============================================================================
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata wget && \
    addgroup -S trainki && adduser -S trainki -G trainki

WORKDIR /app

COPY --from=builder /out/api /app/api
COPY --from=builder /out/basicCollector /app/basicCollector
COPY --from=builder /out/searchAgent /app/searchAgent
COPY --from=builder /out/collector /app/collector
COPY --from=builder /out/validator /app/validator
COPY --from=builder /out/vectorizer /app/vectorizer
COPY --from=frontend-builder /web/dist /app/web/dist

USER trainki

EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/health || exit 1

ENTRYPOINT ["/app/api"]
