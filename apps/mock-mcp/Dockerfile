FROM node:24-alpine@sha256:a0b9bf06e4e6193cf7a0f58816cc935ff8c2a908f81e6f1a95432d679c54fbfd AS build
WORKDIR /src
RUN npm install --global pnpm@11.11.0
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/mock-mcp/package.json ./apps/mock-mcp/package.json
RUN pnpm install --frozen-lockfile --filter @mcp-router/mock-mcp...
COPY apps/mock-mcp ./apps/mock-mcp
RUN pnpm --filter @mcp-router/mock-mcp build

FROM node:24-alpine@sha256:a0b9bf06e4e6193cf7a0f58816cc935ff8c2a908f81e6f1a95432d679c54fbfd
WORKDIR /app
ENV NODE_ENV=production
ARG VERSION=dev
ARG REVISION=unknown
ARG SOURCE=https://github.com/wontaeJeong/mcp-router
ARG CREATED=unknown
LABEL org.opencontainers.image.title="MCP Router Mock MCP" \
      org.opencontainers.image.description="Local test-only Remote MCP server for MCP Router" \
      org.opencontainers.image.version="$VERSION" \
      org.opencontainers.image.revision="$REVISION" \
      org.opencontainers.image.source="$SOURCE" \
      org.opencontainers.image.created="$CREATED" \
      org.opencontainers.image.licenses="LicenseRef-Proprietary"
RUN addgroup -S -g 10001 mock-mcp \
    && adduser -S -D -H -u 10001 -G mock-mcp mock-mcp
COPY --from=build /src/apps/mock-mcp/dist ./dist
COPY --from=build /src/node_modules /node_modules
COPY --from=build /src/apps/mock-mcp/node_modules ./node_modules
COPY --from=build /src/apps/mock-mcp/package.json ./package.json
USER 10001:10001
EXPOSE 3000
CMD ["node", "dist/index.js"]
