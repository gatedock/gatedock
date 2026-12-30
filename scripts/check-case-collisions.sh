#!/usr/bin/env bash
# Fail when two tracked paths collide on a case-insensitive filesystem,
# or when two files in the same directory have stems that differ only by case.
# The stem check catches DateFilter.tsx vs dateFilter.ts: Vite resolves
# "./DateFilter" without an extension, and macOS can load the .ts helper.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

path_dups="$(git ls-files | tr 'A-Z' 'a-z' | sort | uniq -d || true)"
stem_dups="$(
  git ls-files | awk '
    {
      path = $0
      dir = path
      sub(/\/[^\/]+$/, "", dir)
      if (dir == path) dir = "."
      base = path
      sub(/^.*\//, "", base)
      stem = base
      sub(/\.[^.]+$/, "", stem)
      key = tolower(dir) SUBSEP tolower(stem)
      if (!(key in seen_stem)) {
        seen_stem[key] = stem
        files[key] = path
        count[key] = 1
      } else {
        count[key]++
        files[key] = files[key] "\n  " path
        if (seen_stem[key] != stem) conflict[key] = 1
      }
    }
    END {
      for (key in count) {
        if (conflict[key]) print files[key]
      }
    }
  '
)"

status=0
if [[ -n "$path_dups" ]]; then
  echo "Tracked paths that differ only by case:" >&2
  printf '%s\n' "$path_dups" >&2
  status=1
fi
if [[ -n "$stem_dups" ]]; then
  echo "Tracked files whose names differ only by case:" >&2
  printf '%s\n' "$stem_dups" >&2
  status=1
fi
exit "$status"
