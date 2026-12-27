FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go-backend/go.mod go-backend/go.sum ./
RUN go mod download

COPY go-backend/ .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server ./cmd/api

FROM alpine:latest

RUN apk add --no-cache ca-certificates && adduser -D -H appuser

WORKDIR /app
COPY --from=builder /app/server ./server

USER appuser
ENV GIN_MODE=release
EXPOSE 8080

CMD ["./server"]
