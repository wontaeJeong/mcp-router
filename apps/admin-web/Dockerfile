FROM node:24-alpine AS build
WORKDIR /src
RUN npm install --global pnpm@11.11.0
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/admin-web/package.json ./apps/admin-web/package.json
RUN pnpm install --frozen-lockfile --filter @mcp-router/admin-web...
COPY apps/admin-web ./apps/admin-web
RUN pnpm --filter @mcp-router/admin-web build

FROM nginx:1.29-alpine
COPY apps/admin-web/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/apps/admin-web/dist /usr/share/nginx/html/admin
EXPOSE 8080
