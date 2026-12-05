#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for v in "$@"; do
  dir="tmp/$v"
  mkdir -p "$dir" patches
  m=${v//+/,}
  python3 code/candidates.py base/zeros3.go "$dir/zeros3.go" "$m"
  gofmt -w "$dir/zeros3.go"
  cp code/{ma70_test.go,native_test.go,ma70_native_bench_test.go} "$dir/"
  if [[ "$v" != stock ]]; then diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "$dir/zeros3.go" >"patches/$v.patch" || [ "$?" = 1 ]; fi
  (cd "$dir"; go test -c -o engine.test zeros3.go ma70_test.go native_test.go ma70_native_bench_test.go)
done
