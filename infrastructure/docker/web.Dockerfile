FROM node:24.24.0-bookworm-slim AS tools
RUN --mount=type=secret,id=ca_bundle,target=/tmp/ca.pem \
    if [ -f /tmp/ca.pem ]; then export NODE_EXTRA_CA_CERTS=/tmp/ca.pem; fi; \
    npm install --global pnpm@10.30.3
WORKDIR /workspace

FROM tools AS build
ENV NEXT_TELEMETRY_DISABLED=1
COPY . .
RUN --mount=type=cache,target=/pnpm/store --mount=type=secret,id=ca_bundle,target=/tmp/ca.pem \
    if [ -f /tmp/ca.pem ]; then export NODE_EXTRA_CA_CERTS=/tmp/ca.pem; fi; \
    pnpm install --frozen-lockfile --store-dir=/pnpm/store
ARG WEB_APP
RUN pnpm --filter "@open-tag/${WEB_APP}" build && \
    mkdir -p "apps/${WEB_APP}/public"

FROM node:24.24.0-bookworm-slim AS runtime
ARG WEB_APP
ENV NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1 \
    HOSTNAME=0.0.0.0 \
    WEB_APP=${WEB_APP}
RUN apt-get update && \
    apt-get upgrade -y --no-install-recommends && \
    rm -rf /var/lib/apt/lists/* \
      /usr/local/lib/node_modules/npm \
      /usr/local/lib/node_modules/corepack \
      /opt/yarn-* \
      /usr/local/bin/npm \
      /usr/local/bin/npx \
      /usr/local/bin/corepack \
      /usr/local/bin/yarn \
      /usr/local/bin/yarnpkg
WORKDIR /app
COPY --from=build --chown=node:node /workspace/apps/${WEB_APP}/.next/standalone/ ./
COPY --from=build --chown=node:node /workspace/apps/${WEB_APP}/.next/static/ ./apps/${WEB_APP}/.next/static/
COPY --from=build --chown=node:node /workspace/apps/${WEB_APP}/public/ ./apps/${WEB_APP}/public/
USER node
CMD ["sh", "-c", "exec node apps/${WEB_APP}/server.js"]
