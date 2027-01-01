# syntax=docker/dockerfile:1

# ---------------------------------------------------------------------------
# Stage: builder — pasang dependency lalu bangun output Nitro admin Nuxt.
# ---------------------------------------------------------------------------
FROM node:22-alpine AS builder

# pnpm dipasang manual agar versi terkunci dan tidak bergantung pada corepack.
RUN npm install -g pnpm@10

WORKDIR /app

# Salin manifes lebih dulu agar cache layer install tetap valid.
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile --ignore-scripts

# Perbesar heap V8 agar `nuxt build` tidak kehabisan memori pada container
# (default Node hanya ~50% dari memori yang terlihat). Nilai default 1024 MB
# cukup untuk build ini sekaligus aman pada Docker Desktop ber-RAM kecil.
# Naikkan bila perlu: --build-arg NODE_MAX_OLD_SPACE_SIZE=2048
ARG NODE_MAX_OLD_SPACE_SIZE=1024
ENV NODE_OPTIONS="--max-old-space-size=${NODE_MAX_OLD_SPACE_SIZE}"

# Salin sisa kode lalu bangun (nuxt build otomatis menjalankan prepare).
COPY . .
RUN pnpm build

# ---------------------------------------------------------------------------
# Stage: prod — runtime ramping berisi output Nitro, berjalan sebagai non-root.
# ---------------------------------------------------------------------------
FROM node:22-alpine AS prod

RUN apk add --no-cache tzdata && \
    addgroup -g 10001 -S app && \
    adduser -u 10001 -S -G app app

WORKDIR /app

ENV NODE_ENV=production \
    NITRO_PORT=3000 \
    NITRO_HOST=0.0.0.0

COPY --from=builder --chown=app:app /app/.output ./.output

USER app
EXPOSE 3000

HEALTHCHECK --interval=30s --timeout=3s --start-period=20s \
    CMD wget -qO- http://127.0.0.1:3000/ || exit 1

CMD ["node", ".output/server/index.mjs"]
