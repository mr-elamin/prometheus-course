# Use a lightweight Go builder image
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy dependency files and download
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code and build
COPY . .
RUN go build -o custom-exporter main.go

# Final minimal image
FROM alpine:latest

# IMPORTANT: For an exporter to see HOST metrics from inside a container, 
# it needs access to the host's /proc filesystem.
# We will mount this at runtime.

WORKDIR /root/
COPY --from=builder /app/custom-exporter .

EXPOSE 9101

CMD ["./custom-exporter"]
