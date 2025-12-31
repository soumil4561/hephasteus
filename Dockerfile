# ==========Builder stage===========
FROM golang:1.23-alpine AS builder

RUN addgroup -S appgroup && adduser -S appuser -G appgroup -u 10001

ARG CGO_ENABLED=0
ARG GOOS=linux
ARG GOARCH=amd64

ENV CGO_ENABLED=$CGO_ENABLED \
    GOOS=$GOOS \
    GOARCH=$GOARCH

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY internal ./internal
COPY cmd ./cmd

RUN mkdir -p /app && chown -R appuser:appgroup /app
USER appuser

RUN go build -o bin/api ./cmd/api
RUN go build -o bin/worker ./cmd/worker

FROM scratch AS base

WORKDIR /app

COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/bin/api /app/api
COPY --from=builder /app/bin/worker /app/worker

# TODO: add user below when we solve file dist thing
# USER appuser

# ======Target: Api========
FROM base AS api
ENTRYPOINT ["/app/api"]
# ======Target: Worker========
FROM base AS worker
ENTRYPOINT ["/app/worker"]


