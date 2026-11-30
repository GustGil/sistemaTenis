# ==============================================================================
# Stage 1: Build do Frontend React 19 + TailwindCSS v4 (Vite)
# ==============================================================================
FROM node:22-alpine AS builder

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build

# ==============================================================================
# Stage 2: Servidor Nginx com suporte a SPA, Cookies HttpOnly e Streaming SSE
# ==============================================================================
FROM nginx:1.27-alpine

RUN apk add --no-cache wget curl

ENV API_UPSTREAM=http://api:8080

RUN printf '#!/bin/sh\nexport DNS_RESOLVER=$(awk '\''/^nameserver/ && $2 ~ /^[0-9.]+$/ {print $2}'\'' /etc/resolv.conf | tr '\''\\n'\'' '\'' '\'' | xargs)\nif [ -z "$DNS_RESOLVER" ]; then export DNS_RESOLVER="8.8.8.8 1.1.1.1"; fi\n' > /docker-entrypoint.d/16-resolver.envsh \
    && chmod +x /docker-entrypoint.d/16-resolver.envsh

RUN printf '#!/bin/sh\nif [ -n "$API_UPSTREAM" ]; then\n  curl -fsS --max-time 90 "${API_UPSTREAM}/health" >/dev/null 2>&1 &\nfi\n' > /docker-entrypoint.d/17-wake-backend.sh \
    && chmod +x /docker-entrypoint.d/17-wake-backend.sh

COPY nginx.conf /etc/nginx/templates/default.conf.template
COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80

HEALTHCHECK --interval=15s --timeout=5s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:80/ || exit 1

CMD ["nginx", "-g", "daemon off;"]
