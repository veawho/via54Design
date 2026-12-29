# syntax=docker/dockerfile:1

FROM golang:1.26 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/via54-design-mcp ./cmd/mcp-server

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=build /out/via54-design-mcp /app/via54-design-mcp
COPY --from=build /src/templates /app/templates

# internal/util.FindBaseDir() honours VIA54_BASE_DIR before probing for a templates/ dir.
ENV VIA54_BASE_DIR=/app

RUN useradd --create-home --uid 10001 mcp \
    && chown -R mcp:mcp /app

USER mcp

# MCP stdio server: JSON-RPC on stdout, logs on stderr.
ENTRYPOINT ["/app/via54-design-mcp"]
