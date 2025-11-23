# Builder stage
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Enable CGO for SQLite and install build deps
RUN apk add --no-cache build-base sqlite-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build statically linked-ish binary (CGO enabled for sqlite)
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o /tmp/memoryapi ./cmd/memoryapi

# Runtime stage
FROM alpine:3.20
WORKDIR /app

RUN apk add --no-cache ca-certificates sqlite-libs

# Default config and data directory
ENV MEMORY_DB_PATH=/app/data/memory.sqlite \
    MEMORY_SERVER_PORT=8081 \
    MEMORY_EMBEDDING_ENDPOINT=http://host.docker.internal:11434 \
    MEMORY_EMBEDDING_MODEL=nomic-embed-text

COPY --from=builder /tmp/memoryapi /app/memoryapi
COPY configs ./configs

EXPOSE 8081
VOLUME ["/app/data"]

CMD ["/app/memoryapi"]
