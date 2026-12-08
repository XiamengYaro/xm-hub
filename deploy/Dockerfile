# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM node:22-alpine AS web-builder
WORKDIR /src/web
RUN corepack enable
COPY web/package.json web/pnpm-workspace.yaml web/pnpm-lock.yaml* ./
RUN pnpm install --frozen-lockfile || pnpm install
COPY web/ ./
RUN pnpm exec tsc --noEmit && pnpm build

FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS go-builder
WORKDIR /src
ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY --from=web-builder /src/internal/webui/dist ./internal/webui/dist
RUN set -eux; \
    export CGO_ENABLED=0 GOOS="${TARGETOS:-linux}" GOARCH="${TARGETARCH:-amd64}"; \
    if [ "$GOARCH" = "arm" ] && [ "${TARGETVARIANT:-}" = "v7" ]; then export GOARM=7; fi; \
    go build -trimpath -ldflags="-s -w" -o /out/xmhub ./cmd/xmhub

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && mkdir -p /data
COPY --from=go-builder /out/xmhub /usr/local/bin/xmhub

ENV XM_PORT=8080 \
    XM_DATA_DIR=/data \
    XM_AUTH_MODE=local

EXPOSE 8080
VOLUME ["/data"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/api/system/bootstrap >/dev/null || exit 1

ENTRYPOINT ["xmhub"]
CMD ["server"]
