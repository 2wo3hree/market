# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# First copy only the module files
COPY go.mod go.sum ./

# Download dependencies (excluding local replacements)
RUN go mod download -x

# Copy the tools directory (if needed)
COPY tools ../tools/

# Copy the rest of the application
COPY . .

# Build the application
RUN go build -o /main ./cmd/api

# Runtime stage
FROM alpine:latest

WORKDIR /

COPY --from=builder /main /main
COPY .env .

EXPOSE 8042

CMD ["/main"]