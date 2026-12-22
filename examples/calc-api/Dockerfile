FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/calc-api .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/calc-api /app/calc-api
EXPOSE 8093
ENTRYPOINT ["/app/calc-api"]
CMD ["--listen=:8093", "--discovery-key=dev-secret"]
