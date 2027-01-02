# syntax=docker/dockerfile:1

# ---------------------------------------------------------------------------
# Stage: builder — kompilasi binary API statis.
# ---------------------------------------------------------------------------
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache ca-certificates git

WORKDIR /src

# Unduh dependency lebih dulu agar cache layer tetap valid selama
# go.mod / go.sum tidak berubah.
COPY go.mod go.sum ./
RUN go mod download

# Salin sisa kode lalu bangun binary statis (CGO dimatikan agar murni statis).
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# ---------------------------------------------------------------------------
# Stage: dev — hot reload dengan air.
# ---------------------------------------------------------------------------
FROM golang:1.24-alpine AS dev

RUN apk add --no-cache ca-certificates git tzdata && \
    go install github.com/air-verse/air@v1.61.7

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

EXPOSE 8080

# air dijalankan dengan override CLI agar tidak perlu file .air.toml.
# `poll` diaktifkan karena event filesystem dari bind mount host (macOS/Windows)
# tidak selalu diteruskan ke container; tanpa polling perubahan kode tidak
# terdeteksi sehingga container terus memakai build lama.
CMD ["air", \
     "--build.cmd", "go build -o /tmp/air-bin ./cmd/server", \
     "--build.bin", "/tmp/air-bin", \
     "--build.include_ext", "go,mod,sum,sql,tmpl", \
     "--build.exclude_dir", "tmp,vendor,bin,docs", \
     "--build.poll", "true", \
     "--build.poll_interval", "1s"]

# ---------------------------------------------------------------------------
# Stage: prod — image runtime ramping, berjalan sebagai non-root.
# ---------------------------------------------------------------------------
FROM alpine:3.20 AS prod

RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -g 10001 -S app && \
    adduser -u 10001 -S -G app app

COPY --from=builder /out/server /server
RUN chmod +x /server

USER app
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=20s \
    CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1

ENTRYPOINT ["/server"]
