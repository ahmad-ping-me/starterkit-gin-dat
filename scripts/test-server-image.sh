#!/usr/bin/env bash
#
# End-to-end test for the server image (dev/prod):
#   .docker/Dockerfile, .docker/Dockerfile-dev and .docker/config/start.sh
#
# Usage: make test-server-image   (or: ./scripts/test-server-image.sh)
#
# What it does:
#   1. Checks Dockerfile and Dockerfile-dev are identical
#   2. Starts Postgres from .docker/docker-compose-local.yml
#   3. Builds both images
#   4. Runs the image with every config mode supported by start.sh
#      (plain env vars, ENV_CONTENT, ENV_FILE base64, ENV_FILE path)
#   5. Verifies /health, Docker HEALTHCHECK, non-root user, .env permissions, login
#   6. Verifies failure paths (invalid ENV_FILE, unreachable DB) exit non-zero
#   7. Cleans up test containers/images (Postgres is stopped only if this script started it)
set -euo pipefail

cd "$(dirname "$0")/.."

COMPOSE_FILE=".docker/docker-compose-local.yml"
NETWORK="starterkit-gin-dat-local_network-app"
PG_CONTAINER="starterkit-gin-dat-postgres"
IMG_PROD="app-test:prod"
IMG_DEV="app-test:dev"
PREFIX="app-test"
BASE_PORT="${TEST_BASE_PORT:-18001}"

PASS=0
FAIL=0
STARTED_PG=false
TMP_DIR="$(mktemp -d)"
ENV_PATH="${TMP_DIR}/server.env"

ok()   { echo "  ✅ $*"; PASS=$((PASS + 1)); }
bad()  { echo "  ❌ $*"; FAIL=$((FAIL + 1)); }
step() { echo; echo "▶ $*"; }

cleanup() {
    step "Cleanup"
    local ids
    ids="$(docker ps -aq --filter "name=^${PREFIX}-")"
    if [ -n "$ids" ]; then
        # shellcheck disable=SC2086
        docker rm -f $ids >/dev/null 2>&1 || true
    fi
    docker image rm -f "$IMG_PROD" "$IMG_DEV" >/dev/null 2>&1 || true
    if [ "$STARTED_PG" = true ]; then
        docker compose -f "$COMPOSE_FILE" stop postgres >/dev/null 2>&1 || true
        echo "  stopped Postgres (it was started by this script)"
    fi
    rm -rf "$TMP_DIR"
}
trap cleanup EXIT

# wait_exit <container> <seconds>: waits for the container to stop, prints its exit code
wait_exit() {
    local name="$1" timeout="$2" i
    for ((i = 0; i < timeout; i++)); do
        if [ "$(docker inspect -f '{{.State.Running}}' "$name")" = "false" ]; then
            docker inspect -f '{{.State.ExitCode}}' "$name"
            return
        fi
        sleep 1
    done
    echo "still-running"
}

# wait_healthy <container> <seconds>: waits for Docker HEALTHCHECK to report healthy
wait_healthy() {
    local name="$1" timeout="$2" i status
    for ((i = 0; i < timeout; i++)); do
        status="$(docker inspect -f '{{.State.Health.Status}}' "$name" 2>/dev/null || echo missing)"
        case "$status" in
            healthy) return 0 ;;
            missing) return 1 ;;
        esac
        if [ "$(docker inspect -f '{{.State.Running}}' "$name")" = "false" ]; then
            return 1
        fi
        sleep 1
    done
    return 1
}

# ---------------------------------------------------------------------------
step "1. Dockerfile and Dockerfile-dev must be identical"
if cmp -s .docker/Dockerfile .docker/Dockerfile-dev; then
    ok "identical"
else
    bad "Dockerfile and Dockerfile-dev differ:"
    diff .docker/Dockerfile .docker/Dockerfile-dev || true
    exit 1
fi

step "1b. Container port is 8000 everywhere (local, dev, prod)"
APP_PORT=8000
check_contains() {
    local file="$1" pattern="$2" label="$3"
    if grep -Eq -e "$pattern" "$file"; then ok "$label"; else bad "$label (pattern not found in $file)"; fi
}
check_contains .docker/Dockerfile           "^ENV SERVER_PORT=${APP_PORT}$"        "Dockerfile: ENV SERVER_PORT=${APP_PORT}"
check_contains .docker/Dockerfile           "^EXPOSE ${APP_PORT}$"                 "Dockerfile: EXPOSE ${APP_PORT}"
check_contains .docker/Dockerfile           "127\.0\.0\.1:${APP_PORT}/health"      "Dockerfile: HEALTHCHECK on ${APP_PORT}"
check_contains .docker/config/start.sh      "^APP_PORT=${APP_PORT}$"               "start.sh: APP_PORT=${APP_PORT}"
check_contains .docker/Dockerfile-local     "^ENV SERVER_PORT=${APP_PORT}$"        "Dockerfile-local: ENV SERVER_PORT=${APP_PORT}"
check_contains .docker/Dockerfile-local     "^EXPOSE ${APP_PORT}$"                 "Dockerfile-local: EXPOSE ${APP_PORT}"
check_contains "$COMPOSE_FILE"              "SERVER_PORT: \"${APP_PORT}\""         "docker-compose-local: SERVER_PORT=${APP_PORT}"
check_contains "$COMPOSE_FILE"              "- \"${APP_PORT}:${APP_PORT}\""        "docker-compose-local: ports ${APP_PORT}:${APP_PORT}"
if [ "$FAIL" -gt 0 ]; then exit 1; fi

# ---------------------------------------------------------------------------
step "2. Start Postgres (${COMPOSE_FILE})"
if [ "$(docker inspect -f '{{.State.Running}}' "$PG_CONTAINER" 2>/dev/null || echo false)" != "true" ]; then
    STARTED_PG=true
fi
docker compose -f "$COMPOSE_FILE" up -d --wait postgres >/dev/null
ok "Postgres healthy"

cat > "$ENV_PATH" <<'EOF'
APP_ENV=development
JWT_SECRET=local-test-secret-0123456789abcdefghijklmnop
SERVER_HOST=0.0.0.0
SERVER_PORT=9999
SERVER_TIMEZONE=Asia/Jakarta
MASTER_DB_HOST=postgres
MASTER_DB_PORT=5432
MASTER_DB_NAME=db_app
MASTER_DB_USER=user_app
MASTER_DB_PASSWORD=rahasia123
EOF

# ---------------------------------------------------------------------------
step "3. Build images"
docker build -q -f .docker/Dockerfile -t "$IMG_PROD" . >/dev/null
ok "built $IMG_PROD ($(docker image ls "$IMG_PROD" --format '{{.Size}}'))"
docker build -q -f .docker/Dockerfile-dev -t "$IMG_DEV" . >/dev/null
ok "built $IMG_DEV ($(docker image ls "$IMG_DEV" --format '{{.Size}}'))"

# ---------------------------------------------------------------------------
step "4. Run image with each start.sh config mode"
ENV_B64="$(base64 < "$ENV_PATH" | tr -d '\n')"
MODES=(env content b64 path)

run_mode() {
    local mode="$1" port="$2" name="${PREFIX}-$1"
    # Every mode deliberately passes SERVER_PORT=9999 (via env vars or .env);
    # the container must still listen on APP_PORT.
    local args=(-d --name "$name" --network "$NETWORK" -p "${port}:${APP_PORT}")
    case "$mode" in
        env)     args+=(--env-file "$ENV_PATH"); img="$IMG_PROD" ;;
        content) args+=(-e "ENV_CONTENT=$(cat "$ENV_PATH")"); img="$IMG_DEV" ;;
        b64)     args+=(-e "ENV_FILE=${ENV_B64}"); img="$IMG_PROD" ;;
        path)    args+=(-v "${ENV_PATH}:/run/config/server.env:ro" -e "ENV_FILE=/run/config/server.env"); img="$IMG_DEV" ;;
    esac
    docker run "${args[@]}" "$img" >/dev/null
}

port="$BASE_PORT"
for mode in "${MODES[@]}"; do
    run_mode "$mode" "$port"
    port=$((port + 1))
done

# ---------------------------------------------------------------------------
step "5. Verify running containers (waiting for Docker HEALTHCHECK, up to 90s each)"
port="$BASE_PORT"
for mode in "${MODES[@]}"; do
    name="${PREFIX}-${mode}"
    echo " [$mode] port $port"

    if wait_healthy "$name" 90; then
        ok "HEALTHCHECK healthy"
    else
        bad "HEALTHCHECK not healthy; last logs:"
        docker logs --tail 20 "$name" 2>&1 | sed 's/^/      /'
        port=$((port + 1))
        continue
    fi

    if curl -fsS "http://localhost:${port}/health" | grep -q '"status":"healthy"'; then
        ok "GET /health → healthy"
    else
        bad "GET /health not healthy"
    fi

    # Capture logs first: `docker logs | grep -q` can fail under pipefail (SIGPIPE).
    logs="$(docker logs "$name" 2>&1)"
    if grep -q "server listening at 0.0.0.0:${APP_PORT}" <<<"$logs" &&
        grep -q "container port is fixed to ${APP_PORT}" <<<"$logs"; then
        ok "SERVER_PORT=9999 ignored, listening on ${APP_PORT}"
    else
        bad "app did not stay on port ${APP_PORT}"
    fi

    user="$(docker exec "$name" sh -c "ps -o user,args | grep '[s]tarterkit-gin-dat' | awk '{print \$1}'")"
    if [ "$user" = "appuser" ]; then ok "app runs as appuser"; else bad "app runs as '${user}'"; fi

    if [ "$mode" = "env" ]; then
        if docker exec "$name" test -f /app/.env; then bad ".env should not exist in env-var mode"; else ok "no .env written (env vars only)"; fi
    else
        perm="$(docker exec "$name" stat -c '%a %U' /app/.env 2>/dev/null || echo missing)"
        if [ "$perm" = "640 appuser" ]; then ok ".env is 640 appuser"; else bad ".env permissions: ${perm}"; fi
    fi

    port=$((port + 1))
done

step "Login with seeded demo user"
if curl -fsS -X POST "http://localhost:${BASE_PORT}/api/v1/auth/login" \
    -H 'Content-Type: application/json' \
    -d '{"email":"admin@example.local","password":"Password123!"}' | grep -q '"access_token"'; then
    ok "POST /api/v1/auth/login returns access_token"
else
    bad "login failed"
fi

# ---------------------------------------------------------------------------
step "6. Failure paths must exit non-zero"
docker run -d --name "${PREFIX}-bad-envfile" -e 'ENV_FILE=not-base64!!' "$IMG_PROD" >/dev/null
code="$(wait_exit "${PREFIX}-bad-envfile" 30)"
if [ "$code" != "0" ] && [ "$code" != "still-running" ]; then ok "invalid ENV_FILE → exit ${code}"; else bad "invalid ENV_FILE → ${code}"; fi

docker run -d --name "${PREFIX}-bad-db" --network "$NETWORK" --env-file "$ENV_PATH" \
    -e MASTER_DB_HOST=db-does-not-exist "$IMG_PROD" >/dev/null
code="$(wait_exit "${PREFIX}-bad-db" 60)"
if [ "$code" != "0" ] && [ "$code" != "still-running" ]; then ok "unreachable DB → exit ${code}"; else bad "unreachable DB → ${code}"; fi

# ---------------------------------------------------------------------------
echo
echo "════════════════════════════════════"
echo "  Passed: ${PASS}   Failed: ${FAIL}"
echo "════════════════════════════════════"
[ "$FAIL" -eq 0 ]
