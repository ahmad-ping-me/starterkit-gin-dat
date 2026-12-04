# Server image (dev/prod) for starterkit-gin-dat.
#
# .docker/Dockerfile (prod) and .docker/Dockerfile-dev (dev) MUST stay identical;
# environments differ only by the env injected at runtime (see .docker/config/start.sh).
# For local development with hot reload use .docker/Dockerfile-local instead.

# ===============================
# Stage 1: Builder
# ===============================
FROM golang:1.27.3-alpine AS builder

# Memory optimizations for low-memory build hosts. These apply to the
# build stage only and are NOT carried into the runtime image.
# GOGC=400: higher GC threshold during compilation
# GOMAXPROCS=1 / -p 1: single-threaded compilation to reduce peak memory
ENV GOGC=400 \
    GOMAXPROCS=1 \
    CGO_ENABLED=0 \
    GOOS=linux

WORKDIR /src

RUN apk add --no-cache git ca-certificates

# Pre-download dependencies (cached layer)
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# -trimpath: remove file system paths from the binary
# -buildvcs=false: no VCS stamping (no .git in the build context)
# -ldflags="-s -w": strip debug info and symbol table
# SQL migrations and the OpenAPI spec are embedded in the binary.
RUN go build -p 1 -mod=readonly -trimpath -buildvcs=false -ldflags="-s -w" \
    -o /out/starterkit-gin-dat .

# ===============================
# Stage 2: Runtime
# ===============================
FROM alpine:3.24.4

# Runtime dependencies:
# ca-certificates: TLS to external services/DB
# tzdata: time zones (SERVER_TIMEZONE)
# curl: HEALTHCHECK
# su-exec: drop privileges in start.sh
RUN apk add --no-cache ca-certificates tzdata curl su-exec

# Set timezone to GMT+7 (Jakarta)
ENV TZ=Asia/Jakarta
RUN ln -sf /usr/share/zoneinfo/Asia/Jakarta /etc/localtime && \
    echo "Asia/Jakarta" > /etc/timezone

# Non-root user for running the application
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

WORKDIR /app

COPY --from=builder /out/starterkit-gin-dat /usr/local/bin/starterkit-gin-dat
COPY .docker/config/start.sh /usr/local/bin/start.sh
RUN chmod +x /usr/local/bin/starterkit-gin-dat /usr/local/bin/start.sh && \
    chown -R appuser:appgroup /app

# Container port is fixed to 8000 in every environment (local, dev, prod).
# start.sh enforces it, so SERVER_PORT from ENV_FILE/ENV_CONTENT/-e cannot change it.
# Map a different host port with `docker run -p <host>:8000` if needed.
ENV SERVER_PORT=8000
EXPOSE 8000

# Health check (/health on the fixed container port)
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD curl -fsS http://127.0.0.1:8000/health >/dev/null || exit 1

# start.sh prepares /app/.env (optional), then runs the app as appuser.
# Database migrations run inside the app on startup (fail-fast).
ENTRYPOINT ["/usr/local/bin/start.sh"]
