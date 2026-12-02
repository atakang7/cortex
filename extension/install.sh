#!/usr/bin/env sh
set -eu
cd "$(dirname "$0")"
package_manager=$(node -p "require('./package.json').packageManager")
if command -v pnpm >/dev/null 2>&1; then
  pnpm install --frozen-lockfile
elif command -v npx >/dev/null 2>&1; then
  npx --yes "$package_manager" install --frozen-lockfile
else
  COREPACK_ENABLE_DOWNLOAD_PROMPT=0 corepack "$package_manager" install --frozen-lockfile
fi
node scripts/install.cjs "$@"
