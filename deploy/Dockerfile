
# Stage 1: Build
FROM golang:1.27.5-alpine AS builder

WORKDIR /app

COPY go.mod ./

RUN go mod download

COPY cmd cmd
COPY internal internal

RUN CGO_ENABLED=0 go build -trimpath -o /out/meshshare ./cmd/meshshare

RUN CGO_ENABLED=0 go build -trimpath -o /out/tracker ./cmd/tracker


# Stage 2: Runtime
FROM alpine:3.23 AS runtime

RUN addgroup -S meshshare && \
    adduser -S -G meshshare meshshare

COPY --from=builder /out/meshshare /usr/local/bin/meshshare

COPY --from=builder /out/tracker /usr/local/bin/tracker

RUN mkdir /data /downloads && chown meshshare:meshshare /data /downloads
USER meshshare
