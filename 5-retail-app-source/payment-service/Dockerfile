# Stage 1: Build the Go binary securely
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Copy the dependency tracking files first
COPY go.mod go.sum ./
RUN go mod download

# FIX: Copy the entire cmd directory into the container context
COPY cmd/ ./cmd/

# FIX: Instruct the Go compiler to compile out of your cmd subfolder layout
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/...

# Stage 2: Create minimal secure runtime image
FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/main .

EXPOSE 8085

CMD ["./main"]