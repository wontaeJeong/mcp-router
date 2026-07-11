FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY apps/router ./apps/router
RUN CGO_ENABLED=0 go build -trimpath -o /out/router ./apps/router/cmd/router

FROM alpine:3.22
RUN adduser -D -H -u 10001 router
COPY --from=build /out/router /usr/local/bin/router
USER router
EXPOSE 8080
ENTRYPOINT ["router"]
