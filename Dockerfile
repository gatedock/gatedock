# GateDock multi-stage build: React Console + Core Docked Apps + static Go binary (multi-arch)
# SQLite via modernc.org/sqlite — pure Go, CGO not required.

FROM --platform=$BUILDPLATFORM node:22-alpine AS frontend
WORKDIR /src
COPY web/ui/package.json web/ui/package-lock.json* ./web/ui/
COPY web/console/package.json web/console/package-lock.json* ./web/console/
COPY web/core-apps/package.json web/core-apps/package-lock.json* ./web/core-apps/
RUN cd web/ui && npm install
RUN cd web/console && npm install
COPY web/ui/ ./web/ui/
RUN cd web/ui && npm run build
COPY web/console/ ./web/console/
COPY web/core-apps/ ./web/core-apps/
RUN cd web/console && npm run build
RUN cd web/core-apps && npm install && npm run build

FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS build
ARG TARGETOS=linux
ARG TARGETARCH
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/web/console/dist/ ./cmd/gatedock/console/
COPY --from=frontend /src/internal/core/ui/ ./internal/core/ui/
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/gatedock ./cmd/gatedock

FROM alpine:3.20
RUN apk add --no-cache ca-certificates wget \
    && addgroup -S -g 65532 gatedock \
    && adduser -S -u 65532 -G gatedock gatedock \
    && mkdir -p /data \
    && chown gatedock:gatedock /data
WORKDIR /app
COPY --from=build /out/gatedock /app/
COPY config.example.yaml /app/config.example.yaml
USER 65532:65532
EXPOSE 8080
ENV GATEDOCK_LISTEN=:8080 \
    GATEDOCK_DB=/data/gatedock.db \
    GATEDOCK_PUBLIC_URL=http://localhost:8080 \
    GATEDOCK_DEV=false
VOLUME ["/data"]
ENTRYPOINT ["/app/gatedock"]
