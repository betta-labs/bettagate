# Build Stage
FROM golang:1.24-alpine AS builder

ENV GOTOOLCHAIN=auto

WORKDIR /app

# Copy dependency manifests
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build statically compiled binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o bettagate ./cmd/bettagate

# Production Minimal Runtime Stage
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/bettagate /app/bettagate
COPY --from=builder /app/migrations /app/migrations

EXPOSE 8080 8081

ENTRYPOINT ["/app/bettagate"]
