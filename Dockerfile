# ── Build ──
FROM golang:1.27-alpine AS builder
WORKDIR /app
# Dependencies first so code edits don't re-download/re-compile them
COPY go.mod go.sum ./
RUN go mod download && go build modernc.org/sqlite
COPY *.go ./
COPY static ./static
ARG VERSION=dev  # `make docker` passes the real one (git describe); dev hides it in the footer
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o shuffllm .

# ── Run ──
FROM alpine:3.20
# su-exec: the entrypoint uses it to drop root before starting the app
RUN apk add --no-cache su-exec \
 && addgroup -S -g 10001 shuffllm \
 && adduser -S -D -u 10001 -G shuffllm -h /home/shuffllm shuffllm
WORKDIR /app
COPY --from=builder /app/shuffllm .
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
# Storage path is fixed at /data — see DATA-SAFETY.md before changing.
ENV DB_DIR=/data HOST=0.0.0.0 PORT=8080
RUN mkdir -p /data && chown shuffllm:shuffllm /data && chmod 700 /data
VOLUME ["/data"]
EXPOSE 8080
ENTRYPOINT ["docker-entrypoint.sh"]
CMD ["./shuffllm"]
