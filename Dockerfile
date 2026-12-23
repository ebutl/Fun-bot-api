# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS build
WORKDIR /src

COPY go.mod ./
COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/autoshopify .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata

# The binary hardcodes /root/autoshopify/sites.txt
WORKDIR /root/autoshopify

COPY --from=build /out/autoshopify /root/autoshopify/autoshopify
COPY sites.txt /root/autoshopify/sites.txt
COPY scripts /root/autoshopify/scripts

EXPOSE 8080 80
ENTRYPOINT ["/root/autoshopify/autoshopify"]
