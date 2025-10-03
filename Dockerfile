ARG ALPINE_VERSION=3.22
ARG KIWI_VERSION=0.21.0
ARG GO_VERSION=1.24.7
FROM phddy/kiwi:${KIWI_VERSION}-alpine${ALPINE_VERSION} AS kiwi

FROM golang:${GO_VERSION}-alpine${ALPINE_VERSION} AS builder

ENV KIWI_MODEL_PATH='/usr/share/kiwi/models/base'

RUN apk update \
    && apk add --no-cache \
    gcc \
    g++ \
    musl-dev

WORKDIR /src

RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,source=go.sum,target=go.sum \
    --mount=type=bind,source=go.mod,target=go.mod \
    go mod download -x

COPY --from=kiwi /usr/local/include/kiwi /usr/local/include/kiwi
COPY --from=kiwi /usr/local/lib/*kiwi* /usr/local/lib/
COPY --from=kiwi /usr/share/kiwi /usr/share/kiwi

RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,target=. \
    go test ./... && go build -o /usr/bin/kiwi-mcp

FROM kiwi

ENTRYPOINT ["/usr/bin/dumb-init", "--"]

WORKDIR /app

RUN apk add --no-cache dumb-init \
    && touch /app/go.mod

COPY --from=builder /usr/bin/kiwi-mcp /app/kiwi-mcp

CMD ["/app/kiwi-mcp" ]


