#!/usr/bin/env bash
#
# Create a new project from starterkit-gin-dat.
#
# Usage:
#   ./scripts/new-project.sh <target-dir> <go-module-path> [app-name]
#
# Example:
#   ./scripts/new-project.sh ../my-service github.com/my-org/my-service
#
# What it does:
#   1. Copies this starter kit into <target-dir> (without .git, .env, build output)
#   2. Renames identifiers:
#        github.com/ahmad-ping-me/starterkit-gin-dat -> <go-module-path>
#        starterkit-gin-dat                          -> <app-name>
#        starterkit_gin_dat                          -> <app_name>   (Redis prefix)
#        Starterkit Gin DAT                          -> <App Name>   (OpenAPI title)
#   3. Runs go mod tidy, go build ./... and git init in the new project
set -euo pipefail

OLD_MODULE="github.com/ahmad-ping-me/starterkit-gin-dat"
OLD_NAME="starterkit-gin-dat"
OLD_SNAKE="starterkit_gin_dat"
OLD_TITLE="Starterkit Gin DAT"

usage() {
    sed -n '3,9p' "$0" | sed 's/^# \{0,1\}//'
    exit 1
}

[ $# -ge 2 ] && [ $# -le 3 ] || usage

TARGET="$1"
NEW_MODULE="$2"
NEW_NAME="${3:-${NEW_MODULE##*/}}"

if ! [[ "$NEW_MODULE" =~ ^[A-Za-z0-9._~/-]+$ ]]; then
    echo "error: invalid Go module path: $NEW_MODULE" >&2
    exit 1
fi
if ! [[ "$NEW_NAME" =~ ^[a-z0-9][a-z0-9-]*$ ]]; then
    echo "error: app name must be lowercase letters, digits and dashes (got: $NEW_NAME)" >&2
    echo "       pass it explicitly as the third argument" >&2
    exit 1
fi
if [ -e "$TARGET" ] && [ -n "$(ls -A "$TARGET" 2>/dev/null)" ]; then
    echo "error: target directory exists and is not empty: $TARGET" >&2
    exit 1
fi

NEW_SNAKE="${NEW_NAME//-/_}"
NEW_TITLE="$(echo "$NEW_NAME" | tr '-' ' ' | awk '{for (i = 1; i <= NF; i++) $i = toupper(substr($i, 1, 1)) substr($i, 2)} 1')"

SRC="$(cd "$(dirname "$0")/.." && pwd)"

echo "▶ Copying starter kit to $TARGET"
mkdir -p "$TARGET"
tar -C "$SRC" \
    --exclude='./.git' \
    --exclude='./.env' \
    --exclude='./tmp' \
    --exclude='./coverage.out' \
    --exclude='./coverage.html' \
    --exclude="./$OLD_NAME" \
    -cf - . | tar -C "$TARGET" -xf -
TARGET="$(cd "$TARGET" && pwd)"

echo "▶ Renaming identifiers"
echo "    module : $OLD_MODULE -> $NEW_MODULE"
echo "    name   : $OLD_NAME -> $NEW_NAME"
echo "    prefix : ${OLD_SNAKE}_ -> ${NEW_SNAKE}_"
echo "    title  : $OLD_TITLE -> $NEW_TITLE"

export OLD_MODULE NEW_MODULE OLD_NAME NEW_NAME OLD_SNAKE NEW_SNAKE OLD_TITLE NEW_TITLE
find "$TARGET" -type f \
    -not -name 'go.sum' \
    -not -name 'LICENSE' \
    -not -name 'NOTICE' \
    -not -name 'new-project.sh' \
    -print0 |
    while IFS= read -r -d '' f; do
        # Skip binary files.
        if ! grep -Iq . "$f" 2>/dev/null; then
            continue
        fi
        perl -pi -e '
            s/\Q$ENV{OLD_MODULE}\E/$ENV{NEW_MODULE}/g;
            s/\Q$ENV{OLD_NAME}\E/$ENV{NEW_NAME}/g;
            s/\Q$ENV{OLD_SNAKE}\E/$ENV{NEW_SNAKE}/g;
            s/\Q$ENV{OLD_TITLE}\E/$ENV{NEW_TITLE}/g;
        ' "$f"
    done

# The generator is only meaningful inside the starter kit itself: drop it and
# its README section from the new project.
rm -f "$TARGET/scripts/new-project.sh"
perl -0pi -e 's/### Start a new project from this starter kit\n.*?### Run the starter kit itself\n\n//s' "$TARGET/README.md"
perl -pi -e 's/^\*\*Reusable Go \+ Gin API starter kit\*\*$/**Go + Gin API service**/' "$TARGET/README.md"

cd "$TARGET"

if command -v go >/dev/null 2>&1; then
    echo "▶ go mod tidy"
    go mod tidy
    echo "▶ go build ./..."
    go build ./...
else
    echo "⚠ go not found: run 'go mod tidy && go build ./...' yourself"
fi

if command -v git >/dev/null 2>&1 && [ ! -d .git ]; then
    echo "▶ git init"
    git init -q
fi

cat <<EOF

✅ Created $NEW_NAME at $TARGET

Next steps:
  cd $TARGET
  cp .env.example .env      # then set JWT_SECRET and DB settings
  make local                # Postgres + Redis + app with hot reload
  make test

Review README.md, api/openapi.yaml and the sample auth/user code,
and remove what this service does not need.
EOF
