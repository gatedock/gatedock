# GateDock multi-stage build: React Console + static Go binary
FROM node:22-alpine AS console
WORKDIR /src/web/console
COPY web/console/package.json web/console/package-lock.json* ./
RUN npm install
COPY web/console/ ./
RUN npm run build

FROM golang:1.22-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=console /src/web/console/dist/ ./cmd/gatedock/console/
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/gatedock ./cmd/gatedock

FROM alpine:3.20
RUN apk add --no-cache ca-certificates wget
WORKDIR /app
COPY --from=build /out/gatedock /app/
COPY config.example.yaml /app/config.example.yaml
EXPOSE 8080
ENV GATEDOCK_DB=/data/gatedock.db
VOLUME ["/data"]
ENTRYPOINT ["/app/gatedock"]
CMD ["--dev", "--listen", ":8080", "--db", "/data/gatedock.db", "--public-url", "http://localhost:8080"]
