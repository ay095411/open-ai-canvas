# syntax=docker/dockerfile:1.7

FROM node:22.19-alpine

RUN apk add --no-cache ca-certificates wget \
    && addgroup -S app \
    && adduser -S app -G app

WORKDIR /app
COPY backend/agent-runtime/pi/package.json backend/agent-runtime/pi/package-lock.json /app/agent-runtime/
RUN npm ci --omit=dev --ignore-scripts --prefix /app/agent-runtime
COPY backend/agent-runtime/pi/agent-runtime.mjs /app/agent-runtime/agent-runtime.mjs
COPY yingce-agent/server.mjs yingce-agent/run-directories.mjs yingce-agent/session-admission.mjs /app/

ENV NODE_ENV=production
USER app
EXPOSE 8081
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 CMD wget -qO- http://127.0.0.1:8081/healthz >/dev/null || exit 1
CMD ["node", "server.mjs"]

# 构建元信息：由 CI 通过 build-args 传入，服务器上 `docker image inspect` 即可看出
# 跑的是哪次提交，不必再靠 created 时间猜。放在文件末尾是为了让上面的 COPY/RUN 层
# 不受每次构建变化的 ARG 影响，继续命中缓存。
# 注意：revision 每次提交都变，因此镜像 digest 也会每次提交都变 —— 部署时
# `docker compose up -d` 会重建 agent 容器（即使 agent 代码没改）。
ARG BUILD_VERSION=dev
ARG BUILD_COMMIT=unknown
ARG BUILD_TIME=unknown
LABEL org.opencontainers.image.title="yingce-agent" \
      org.opencontainers.image.description="影策 Agent 运行时：隔离执行短剧与电商会话" \
      org.opencontainers.image.version="${BUILD_VERSION}" \
      org.opencontainers.image.revision="${BUILD_COMMIT}" \
      org.opencontainers.image.created="${BUILD_TIME}"
