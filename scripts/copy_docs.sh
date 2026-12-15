#!/bin/sh
# Copies the language's documentation into the tool, which embeds it for
# of-lang docs: the cheat sheet, the pages of the reference and the pages of
# the language by example. Run it after any change to those pages; a test of
# the tool fails while the copy differs from them.
set -eu
root="$(cd "$(dirname "$0")/.." && pwd)"
dest="$root/cli/internal/controller/internal/langdocs/pages"
rm -rf "$dest"
mkdir -p "$dest/reference" "$dest/by-example"
cp "$root/language/cheatsheet.md" "$dest/cheatsheet.md"
cp "$root"/language/reference/*.md "$dest/reference/"
for page in "$root"/docs/by-example/*.md; do
  [ "$(basename "$page")" = README.md ] || cp "$page" "$dest/by-example/"
done
