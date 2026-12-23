# GateDock multi-stage build: React Console + static Go binary (multi-arch)
# SQLite via modernc.org/sqlite — pure Go, CGO not required.

FROM --platform=$BUILDPLATFORM node:22-alpine AS console
WORKDIR /src/web/console
COPY web/console/package.json web/console/package-lock.json* ./
RUN npm install
COPY web/console/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS build
ARG TARGETOS=linux
ARG TARGETARCH
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=console /src/web/console/dist/ ./cmd/gatedock/console/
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
