
ARG GO_VERSION=1.25

FROM golang:${GO_VERSION}-bookworm

WORKDIR /workspace

RUN apt-get update && apt-get install -y --no-install-recommends \
    git \
    make \
    curl \
    ca-certificates \
    && rm -rf /var/lib/apt/lists

ENV CGO_ENABLED=1
