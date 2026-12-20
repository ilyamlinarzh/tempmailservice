FROM golang:1.25-bookworm AS builder

WORKDIR /workspace

COPY . .

RUN CGO_ENABLED=0 go build \
    -o /app/core-service \
    ./services/core-service/cmd/app

FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/core-service ./core-service
COPY --from=builder /workspace/docs ./docs
COPY --from=builder /workspace/services/core-service/config.yaml ./config.yaml

ENV CONFIG_PATH=/app/config.yaml

EXPOSE 8080 50051

CMD ["./core-service"]