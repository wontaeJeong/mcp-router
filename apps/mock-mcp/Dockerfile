FROM node:24-alpine AS build
WORKDIR /src
RUN npm install --global pnpm@11.11.0
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/mock-mcp/package.json ./apps/mock-mcp/package.json
RUN pnpm install --frozen-lockfile --filter @mcp-router/mock-mcp...
COPY apps/mock-mcp ./apps/mock-mcp
RUN pnpm --filter @mcp-router/mock-mcp build

FROM node:24-alpine
WORKDIR /app
ENV NODE_ENV=production
COPY --from=build /src/apps/mock-mcp/dist ./dist
COPY --from=build /src/node_modules /node_modules
COPY --from=build /src/apps/mock-mcp/node_modules ./node_modules
COPY --from=build /src/apps/mock-mcp/package.json ./package.json
EXPOSE 3000
CMD ["node", "dist/index.js"]
