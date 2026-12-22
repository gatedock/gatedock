# React Calculator Docked App — Vite build + tiny Go static/API server
FROM node:22-alpine AS ui
WORKDIR /src
COPY package.json package-lock.json* ./
RUN npm install
COPY index.html vite.config.ts tsconfig.json tsconfig.app.json ./
COPY src ./src
RUN npm run build

FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY server/main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/calc-react .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/calc-react /app/calc-react
COPY --from=ui /src/dist /app/dist
EXPOSE 8091
ENTRYPOINT ["/app/calc-react"]
CMD ["--listen=:8091", "--static=/app/dist", "--discovery-key=dev-secret"]
