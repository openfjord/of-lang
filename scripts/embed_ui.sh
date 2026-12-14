#!/usr/bin/env bash
# Builds the web app of of-lang ui from a checkout of openfjord/of-lang-ui,
# puts it where the binary embeds it, and builds of-lang. The checkout is
# ../of-lang-ui, beside this repository, unless OF_LANG_UI names another.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
ui="${OF_LANG_UI:-$root/../of-lang-ui}"
app="$root/cli/internal/controller/internal/webapp/dist/app"

if [ ! -f "$ui/package.json" ]; then
  echo "no checkout of openfjord/of-lang-ui at $ui; clone it there, or set OF_LANG_UI" >&2
  exit 1
fi

(cd "$ui" && pnpm install --frozen-lockfile && pnpm build)
rm -rf "$app"
cp -R "$ui/dist" "$app"
(cd "$root/cli" && go build -o of-lang ./cmd/of-lang)
echo "built cli/of-lang with the web app of $ui"
