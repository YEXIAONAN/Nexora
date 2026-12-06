# syntax=docker/dockerfile:1.7
FROM node:24-alpine AS build

WORKDIR /app
RUN corepack enable

COPY apps/web/package.json apps/web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile

COPY apps/web/ ./
ARG VITE_API_BASE_URL=
ENV VITE_API_BASE_URL=${VITE_API_BASE_URL}
RUN pnpm build

FROM nginx:1.29-alpine

# The official image starts its master process as root. Nothing in this image
# needs that: it listens on 8080 and serves static files. Drop to the
# unprivileged `nginx` user that the base image already provides, after handing
# it the runtime paths nginx writes to (pid file, cache and log directories).
RUN chown -R nginx:nginx /var/cache/nginx /run /var/log/nginx

COPY infra/docker/nginx.conf /etc/nginx/conf.d/default.conf
COPY infra/docker/security-headers.conf /etc/nginx/security-headers.conf
COPY --from=build /app/dist /usr/share/nginx/html

USER nginx

EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/ >/dev/null || exit 1
