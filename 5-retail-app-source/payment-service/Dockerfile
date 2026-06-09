# Stage 1: Dynamic Build
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Install prerequisites
RUN apk add --no-cache git ca-certificates

# Copy source code files
COPY cmd/ ./cmd/

# Single execution line prevents Docker layer caching errors
RUN go mod init payment-service && \
    go get github.com/gin-gonic/gin@v1.9.1 && \
    go get github.com/prometheus/client_golang@v1.19.0 && \
    go mod tidy && \
    CGO_ENABLED=0 GOOS=linux go build -o payment-app ./cmd/main.go

# Stage 2: Runtime
FROM gcr.io/distroless/static-debian12:latest-amd64
WORKDIR /
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/payment-app /payment-app
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/payment-app"]