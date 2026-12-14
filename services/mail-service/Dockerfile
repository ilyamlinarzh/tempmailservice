
FROM golang:1.25-bookworm AS builder

WORKDIR /workspace

COPY . .

RUN CGO_ENABLED=0 go build \
    -o /app/mail-service \
    ./services/mail-service/cmd/app

FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/mail-service ./mail-service

EXPOSE 2525

CMD ["./mail-service"]
