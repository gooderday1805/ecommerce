# syntax=docker/dockerfile:1

# ---------- build: Node → dist/ ----------
FROM node:22.21.1-alpine AS build
WORKDIR /app

# Cài dependency trước để tận dụng cache layer (chỉ chạy lại khi package*.json đổi)
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund

COPY . .
RUN npm run build

# ---------- runtime: chỉ Nginx + file tĩnh, chạy non-root (uid 101), cổng 8080 ----------
FROM nginxinc/nginx-unprivileged:1.28-alpine

# nginx.conf là template: entrypoint của image chạy envsubst → /etc/nginx/conf.d/default.conf
COPY nginx.conf /etc/nginx/templates/default.conf.template
COPY --from=build /app/dist /usr/share/nginx/html

# Đổi backend lúc chạy, không cần build lại: docker run -e API_UPSTREAM=http://api:5000 ...
ENV API_UPSTREAM=http://be:5000 \
    NGINX_ENTRYPOINT_LOCAL_RESOLVERS=1

USER 101
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1
