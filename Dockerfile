# syntax=docker/dockerfile:1
#
# Local development image. Uses the same build.go as CI and release builds.

FROM golang:1.24-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go run build.go -o /out/md2html


FROM alpine:3.21

LABEL org.opencontainers.image.title="md2html"
LABEL org.opencontainers.image.description="Preview rendered Markdown in a browser"

RUN apk add --no-cache ca-certificates \
    && mkdir -p /data \
    && chmod 755 /data

COPY --from=builder /out/md2html /usr/local/bin/md2html
COPY docker/entrypoint.sh /entrypoint.sh
RUN chmod 755 /entrypoint.sh

WORKDIR /data
ENV MD2HTML_HOST=0.0.0.0
ENV MD2HTML_PORT=8080
EXPOSE 8080

ENTRYPOINT ["/entrypoint.sh"]
CMD ["/data/README.md"]
