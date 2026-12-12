#!/usr/bin/env bash
# From a checkout containing the immutable upstream pin, export a test base
# without checking out or writing to any branch. Run from the audit work root.
set -euo pipefail
[[ $# -ge 1 && $# -le 2 ]] || {
  echo "usage: $0 EXISTING_GIT_CHECKOUT [NEW_TEST_BASE]" >&2; exit 2;
}
repo="$(realpath "$1")"
dst="${2:-recovery-df82-83-0796cc9}"
[[ ! -e "$dst" ]] || { echo "refusing to overwrite $dst" >&2; exit 2; }
pin=0796cc9ed88035b0f0ab2eb330faddd6a65dd936
engine=649a7525f33c60466fbab33a24e5dac106814c97
test "$(git -C "$repo" rev-parse "$pin:zeros3.go")" = "$engine"
mkdir -- "$dst"
while IFS=$'\t' read -r info path; do
  case "$path" in
    go.mod|zeros3.go|*_test.go)
      [[ "$path" != */* ]]
      read -r mode type sha <<<"$info"
      test "$type" = blob
      git -C "$repo" show "$pin:$path" >"$dst/$path"
      test "$(git hash-object "$dst/$path")" = "$sha"
      ;;
  esac
done < <(git -C "$repo" ls-tree "$pin")
test -s "$dst/zeros3.go" && test -s "$dst/go.mod"
printf 'Prepared immutable test source at %s\n' "$dst"
