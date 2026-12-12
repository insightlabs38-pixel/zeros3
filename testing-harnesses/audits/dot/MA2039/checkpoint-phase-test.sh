#!/usr/bin/env bash
set -euo pipefail
. "$(dirname "$0")/checkpoint-phase.sh"
temp="$(mktemp -d)"; trap 'rm -rf -- "$temp"' EXIT
a="$(mktemp -d /tmp/zeros3-build.XXXXX)"; b="$(mktemp -d /tmp/zeros3-build.XXXXX)"
trap 'rmdir -- "$a" "$b"; rm -rf -- "$temp"' EXIT
export AUDIT_INPUT_KEY="engine:example;fixtures-checksummed;go:1.27"
export AUDIT_CANONICAL_BUILD_TMP=1
log="$temp/native.log"; count="$temp/count"
cmd='printf "ran\n" >>"$1"; printf "valid\n"'
invoke(){
  checkpoint_phase phase "$log" env GOTMPDIR="$1" TMPDIR="$2" bash -c "$cmd" _ "$count"
}
invoke "$a" ext4
invoke "$b" ext4
test "$(wc -l <"$count")" = 1
invoke "$b" tmpfs
test "$(wc -l <"$count")" = 2
echo edited >>"$log"
invoke "$a" tmpfs
test "$(wc -l <"$count")" = 3
AUDIT_INPUT_KEY="another-engine" invoke "$b" tmpfs
test "$(wc -l <"$count")" = 4
if checkpoint_phase fail "$temp/fail.log" env GOTMPDIR="$b" bash -c 'exit 17'; then
  echo unexpected successful checkpoint >&2; exit 3
else
  test "$?" = 17
  test ! -e "$temp/fail.log.fail.sha256"
fi
export AUDIT_CANONICAL_BUILD_TMP=0
invoke "$a" tmpfs
invoke "$b" tmpfs
test "$(wc -l <"$count")" = 6
test "$(grep -cx valid "$log")" = 1
echo "All checkpoint controls passed"
