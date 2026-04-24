FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go build -o webhook-receiver main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/webhook-receiver .
EXPOSE 9595
CMD ["./webhook-receiver"]
