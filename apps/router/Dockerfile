FROM golang:1.26.5-alpine@sha256:0178a641fbb4858c5f1b48e34bdaabe0350a330a1b1149aabd498d0699ff5fb2 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY apps/router ./apps/router
RUN CGO_ENABLED=0 go build -trimpath -o /out/router ./apps/router/cmd/router

FROM alpine:3.23@sha256:fd791d74b68913cbb027c6546007b3f0d3bc45125f797758156952bc2d6daf40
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
RUN apk upgrade --no-cache \
    && apk add --no-cache ca-certificates postgresql-client \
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
