#!/bin/sh
set -eu

cd /app

echo "Starting starterkit-gin-dat..."
umask 077

# Owner and binary path
APP_OWNER="appuser:appgroup"
APP_BIN="/usr/local/bin/starterkit-gin-dat"

# Configuration sources (the app reads both; process env vars win over .env):
#   - Environment variables passed to the container (e.g. docker run --env-file / -e)
#   - Optional /app/.env, materialized below from ENV_FILE or ENV_CONTENT
# If neither ENV_FILE nor ENV_CONTENT is set, no .env is written and the app
# runs on environment variables only.

# 1) If ENV_FILE is a path to a file, copy it
if [ -n "${ENV_FILE:-}" ] && [ -f "${ENV_FILE}" ]; then
    echo "Using .env from ENV_FILE path"
    cp "${ENV_FILE}" .env
# 2) Else if ENV_FILE is set, treat it as inline base64
elif [ -n "${ENV_FILE:-}" ]; then
    echo "Decoding ENV_FILE (base64) to .env"
    if ! printf "%s" "$ENV_FILE" | base64 -d > .env 2>/dev/null; then
        echo "error: ENV_FILE is neither an existing file nor valid base64" >&2
        rm -f .env
        exit 1
    fi
# 3) Else use ENV_CONTENT (raw .env content)
elif [ -n "${ENV_CONTENT:-}" ]; then
    echo "Writing .env from ENV_CONTENT"
    printf "%s\n" "${ENV_CONTENT}" > .env
fi

if [ -f .env ]; then
    chmod 640 .env
    chown "${APP_OWNER}" .env
fi

# Ensure proper ownership for application files
chown -R "${APP_OWNER}" /app

# Container port is fixed to 8000 in every environment (local, dev, prod).
# Process env vars take precedence over .env, so exporting it here overrides any
# SERVER_PORT coming from ENV_FILE, ENV_CONTENT or `docker run -e`.
APP_PORT=8000
if [ -n "${SERVER_PORT:-}" ] && [ "${SERVER_PORT}" != "${APP_PORT}" ]; then
    echo "warning: SERVER_PORT=${SERVER_PORT} ignored; container port is fixed to ${APP_PORT}" >&2
fi
if [ -f .env ]; then
    ENV_FILE_PORT="$(sed -n "s/^[[:space:]]*SERVER_PORT[[:space:]]*=[[:space:]]*[\"']\{0,1\}\([^\"'[:space:]]*\).*/\1/p" .env | tail -n 1)"
    if [ -n "${ENV_FILE_PORT}" ] && [ "${ENV_FILE_PORT}" != "${APP_PORT}" ]; then
        echo "warning: SERVER_PORT=${ENV_FILE_PORT} in .env ignored; container port is fixed to ${APP_PORT}" >&2
    fi
fi
export SERVER_PORT="${APP_PORT}"

# Drop privileges and start the Go app.
# Pending SQL migrations are applied by the app on startup; if they fail the
# app exits non-zero instead of serving traffic on an outdated schema.
exec su-exec "${APP_OWNER}" "${APP_BIN}"
