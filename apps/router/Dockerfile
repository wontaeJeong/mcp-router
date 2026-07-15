FROM golang:1.24-alpine@sha256:8bee1901f1e530bfb4a7850aa7a479d17ae3a18beb6e09064ed54cfd245b7191 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY apps/router ./apps/router
RUN CGO_ENABLED=0 go build -trimpath -o /out/router ./apps/router/cmd/router

FROM alpine:3.22@sha256:310c62b5e7ca5b08167e4384c68db0fd2905dd9c7493756d356e893909057601
ARG VERSION=dev
ARG REVISION=unknown
ARG SOURCE=https://github.com/wontaeJeong/mcp-router
ARG CREATED=unknown
LABEL org.opencontainers.image.title="MCP Router" \
      org.opencontainers.image.description="Authenticated Remote MCP reverse proxy" \
      org.opencontainers.image.version="$VERSION" \
      org.opencontainers.image.revision="$REVISION" \
      org.opencontainers.image.source="$SOURCE" \
      org.opencontainers.image.created="$CREATED" \
      org.opencontainers.image.licenses="LicenseRef-Proprietary"
RUN apk add --no-cache ca-certificates postgresql-client \
    && adduser -D -H -u 10001 router
COPY --from=build /out/router /usr/local/bin/router
COPY apps/router/docker-entrypoint.sh /usr/local/bin/docker-entrypoint
COPY apps/router/migrations /usr/local/share/mcp-router/migrations
RUN chmod 0555 /usr/local/bin/router /usr/local/bin/docker-entrypoint \
    && chmod -R a=rX /usr/local/share/mcp-router/migrations
USER router
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/docker-entrypoint"]
CMD ["router"]
