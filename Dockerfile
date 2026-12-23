# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS build
WORKDIR /src

# Module is stdlib-only, so no go.sum. COPY go.mod first for cache.
COPY go.mod ./
COPY main.go ./
COPY cmd ./cmd

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/autoshopify . \
 && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
RUN adduser -D -H -u 10001 appuser
USER appuser

COPY --from=build /out/autoshopify /usr/local/bin/autoshopify
COPY --from=build /out/server /usr/local/bin/server
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/server"]
