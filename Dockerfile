# syntax=docker/dockerfile:1

# ---- Build stage ----
FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Build the binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/server.exe ./cmd/server

# ---- Runtime stage ----
FROM alpine:3.18
WORKDIR /app
COPY --from=builder /app/server.exe .
# Copy any needed config files (optional)
COPY --from=builder /src/config ./config
# Ensure uploads directory exists
RUN mkdir -p /app/uploads
EXPOSE 8080
CMD ["./server.exe"]