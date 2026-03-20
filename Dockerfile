# Build stage
FROM golang:1.25.0 AS builder

WORKDIR /app
COPY . .

RUN go mod tidy
RUN go build -o app
RUN mkdir -p /app/log

# Run stage
FROM debian:bookworm-slim

WORKDIR /app
COPY --from=builder /app/app .
COPY --from=builder /app/.env .
COPY --from=builder /app/log ./log

EXPOSE 8080

CMD ["./app"]