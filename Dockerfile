# Stage 1: Build binary Go
FROM golang:alpine AS builder

WORKDIR /app

# Copy go.mod & go.sum dulu agar layer dependency ter-cache oleh Docker
COPY go.mod go.sum ./
RUN go mod download

# Copy seluruh source code dan build binary statis untuk Linux
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/api

# Stage 2: Runtime image yang sangat ringan (~15-20 MB)
FROM alpine:latest

# Wajib agar koneksi TLS/SSL ke Supabase (dan nanti API LLM) berjalan normal
RUN apk --no-cache add ca-certificates

WORKDIR /app
COPY --from=builder /app/server .

ENV GIN_MODE=release
EXPOSE 8080

CMD ["./server"]