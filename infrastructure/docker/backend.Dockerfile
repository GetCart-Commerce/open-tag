FROM golang:1.26.12-bookworm AS base
WORKDIR /workspace

FROM base AS tools
ARG TARGETARCH
RUN --mount=type=secret,id=ca_bundle,target=/etc/ssl/certs/ca-certificates.crt \
    case "$TARGETARCH" in \
      amd64) arch=x86_64; checksum=8b3eee9845cd87d827ba1abddb85235fb3684f9fb1666426f647ddd12fd29efe ;; \
      arm64) arch=arm64; checksum=dfafe0254b0058cabf016234a500df5ada1623ed034e9473cee9fe4ed07ca090 ;; \
      *) exit 1 ;; esac && \
    curl -fsSL "https://github.com/pressly/goose/releases/download/v3.26.0/goose_linux_${arch}" -o /usr/local/bin/goose && \
    echo "$checksum  /usr/local/bin/goose" | sha256sum -c - && chmod 755 /usr/local/bin/goose

FROM base AS build
ENV CGO_ENABLED=0
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=secret,id=ca_bundle,target=/etc/ssl/certs/ca-certificates.crt \
    go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=secret,id=ca_bundle,target=/etc/ssl/certs/ca-certificates.crt \
    for service in api ingestion worker notification; do \
      go build -trimpath -o "/out/open-tag-${service}" "./services/${service}" || exit 1; \
    done

FROM alpine:3.22.8 AS runtime
RUN apk upgrade --no-cache
COPY --from=build /out/ /usr/local/bin/
USER 65532:65532
CMD ["open-tag-api"]
