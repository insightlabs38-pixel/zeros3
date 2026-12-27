#!/usr/bin/env bash
# Independent reference or supplemental final-source holdout. No engine edits.
set -euo pipefail
[[ $# = 6 ]] || { echo 'Usage: qualify-reference.sh EXACT_GO EXACT_BLOB STUDY_DIR TEST_REGEX HELPERS_GO OUTPUT_DIR' >&2;exit 2; }
base=$(realpath "$1"); expected="$2";study=$(realpath "$3");select="$4";helpers=$(realpath "$5")
mkdir -p "$6";out=$(realpath "$6")
[[ "$(git hash-object "$base")" == "$expected" ]] || { echo 'Exact source mismatch' >&2;exit 2; }
[[ "$out" != "$study" && "$out" != "$(dirname "$base")" ]]
build=$(mktemp -d "${TMPDIR:-/tmp}/zeros3-ref.XXXXXX")
trap 'rm -rf -- "$build"' EXIT
mkdir "$build/src" "$build/run"
cp "$base" "$build/src/zeros3.go";cp "$helpers" "$build/src/owner_helpers_test.go"
cp "$study/regression_test.go" "$build/src/"
[[ ! -f "$study/stock_oracle_test.go" ]] || cp "$study/stock_oracle_test.go" "$build/src/"
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS="${GOMAXPROCS:-2}" GOGC="${GOGC:-35}" GOTMPDIR="$build/run"
cd "$build/src"
go version > "$out/go-version.txt"
sha256sum "$base" "$helpers" "$study/regression_test.go" > "$out/inputs.sha256"
[[ ! -f "$study/stock_oracle_test.go" ]] || sha256sum "$study/stock_oracle_test.go" >> "$out/inputs.sha256"
status=0
go test -c -o "$build/test" *.go > "$out/build.txt" 2>&1 || status=$?
echo "$status" > "$out/build.exit"
if [[ "$status" == 0 ]]; then
  GOGC=90 "$build/test" -test.run "$select" -test.v -test.timeout=15m > "$out/panel.txt" 2>&1 || status=$?
  if [[ "$status" == 0 ]] && { ! grep -q '^=== RUN ' "$out/panel.txt" || ! grep -q '^--- PASS: ' "$out/panel.txt"; };then status=125;fi
  echo "$status" > "$out/panel.exit"
fi
cmp "$base" zeros3.go
echo "$status" > "$out/qualification.exit"
exit "$status"
