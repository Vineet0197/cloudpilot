ARG GO_VERSION=1.26.3
ARG ALPINE_VERSION=3.22

FROM golang:${GO_VERSION}-alpine${ALPINE_VERSION} AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/cloudpilot-server \
    ./cmd/cloudpilot-server

FROM alpine:${ALPINE_VERSION} AS runtime

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata git \
    && addgroup -S cloudpilot \
    && adduser -S -G cloudpilot -h /app cloudpilot

COPY --from=builder /out/cloudpilot-server /app/cloudpilot-server
COPY configs ./configs

ENV GIN_MODE=release
ENV CLOUDPILOT_APP_ENVIRONMENT=prod
ENV CLOUDPILOT_HTTP_HOST=0.0.0.0
ENV CLOUDPILOT_HTTP_PORT=8001

EXPOSE 8001

USER cloudpilot

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8001/health >/dev/null || exit 1

ENTRYPOINT ["/app/cloudpilot-server"]
