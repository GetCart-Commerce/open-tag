FROM golang:1.25.14-bookworm AS go-toolchain

FROM node:24.24.0-bookworm-slim
COPY --from=go-toolchain /usr/local/go/ /usr/local/go/
ENV PATH="/usr/local/go/bin:${PATH}"
RUN apt-get update && \
    apt-get install --no-install-recommends --yes ca-certificates git make sudo && \
    rm -rf /var/lib/apt/lists/* && \
    npm install --global pnpm@10.30.3 && \
    printf 'node ALL=(root) NOPASSWD:ALL\n' > /etc/sudoers.d/node && \
    chmod 0440 /etc/sudoers.d/node
