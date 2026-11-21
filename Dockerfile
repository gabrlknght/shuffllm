# ── Build ──
FROM golang:1.26-alpine AS builder
WORKDIR /app
# Dependencies first so code edits don't re-download/re-compile them
COPY go.mod go.sum ./
RUN go mod download && go build modernc.org/sqlite
COPY *.go ./
COPY static ./static
ARG VERSION=docker
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o llm-reviewer .

# ── Run ──
FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/llm-reviewer .
# Storage path is fixed at /data — see DATA-SAFETY.md before changing.
ENV DB_DIR=/data HOST=0.0.0.0 PORT=8080
RUN mkdir -p /data
VOLUME ["/data"]
EXPOSE 8080
CMD ["./llm-reviewer"]
