# Build stage
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -o /server ./cmd/server/main.go

# Runtime stage
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /server .

# Create data directory for SQLite
RUN mkdir -p /app/data

EXPOSE 8080

ENV SERVER_PORT=8080
ENV DB_PATH=/app/data/ordertable.db
ENV JWT_SECRET=change-me-in-production-please

CMD ["./server"]
