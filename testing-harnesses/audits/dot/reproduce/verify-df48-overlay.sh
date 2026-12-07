#!/usr/bin/env bash
# Verify the audit overlay against exact closed DF48. The checkout is read-only.
set -euo pipefail
if [[ $# -gt 1 ]]; then echo "usage: bash $0 [new-output-file]" >&2; exit 2; fi
out=${1:-}
here=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
audit=$(cd -- "$here/.." && pwd -P)
repo=$(git -C "$audit" rev-parse --show-toplevel)
scratch=$(mktemp -d)
trap 'rm -f -- "$scratch/zeros3.go" "$scratch/start.patch"; rmdir -- "$scratch"' EXIT
digest() { sha256sum -- "$1" | cut -d ' ' -f1; }
expect() {
  local actual
  actual=$(digest "$1")
  if [[ "$actual" != "$2" ]]; then echo "digest mismatch for $1: $actual, expected $2" >&2; exit 1; fi
}
read -r base_rev base_hash < "$here/DF48_BASE.tsv"
git -C "$repo" show "$base_rev:zeros3.go" > "$scratch/zeros3.go"
expect "$scratch/zeros3.go" "$base_hash"
printf 'DF48\t%s\n' "$base_hash"
cat -- "$audit/MA338/patches"/df48-aggregate.patch.part-* > "$scratch/start.patch"
read -r aggregate_hash _ < "$audit/MA338/patches/df48-aggregate.joined.sha256"
expect "$scratch/start.patch" "$aggregate_hash"
# Patch only the temporary single-file checkout, never the repository root.
cd -- "$scratch"
while IFS=$'\t' read -r id patch raw; do
  case "$patch" in
    @aggregate) patch="$scratch/start.patch";;
    *) patch="$audit/$patch";;
  esac
  git apply --check -- "$patch"
  git apply -- "$patch"
  expect "$scratch/zeros3.go" "$raw"
  printf '%s\t%s\n' "$id" "$raw"
done < "$here/DF48_CHAIN.tsv"
if [[ -n "$out" ]]; then
  # Relative output is resolved in the original caller directory.
  case "$out" in /*) ;; *) out="$OLDPWD/$out";; esac
  (set -o noclobber; cat -- "$scratch/zeros3.go" > "$out")
fi
