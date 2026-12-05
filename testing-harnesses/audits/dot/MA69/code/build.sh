#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for k in "$@"; do
  mkdir -p "tmp/$k" patches
  m=$k
  [[ "$k" != combined ]] || m=stage,clip,ptrs,unique,unitload,restart,halo,prefix
  [[ "$k" != stages ]] || m=stage,prefix,unitload
  [[ "$k" != norm ]] || m=ptrs,unique,restart,halo
  [[ "$k" != read ]] || m=clip,scratch
  [[ "$k" != full ]] || m=stage,clip,ptrs,unique,unitload,restart,halo,prefix,scratch
  [[ "$k" != cold-stock ]] || m=stock
  [[ "$k" != norm-final ]] || m=ptrs,unique,restart,halo
  python3 code/candidates.py base/zeros3.go "tmp/$k/zeros3.go" "$m"
  gofmt -w "tmp/$k/zeros3.go"
  if [[ "$k" != stock ]]; then diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "tmp/$k/zeros3.go" >"patches/$k.patch" || [ "$?" = 1 ]; fi
  cp code/ma69_test.go "tmp/$k/"
  cp code/ma69_cold_test.go "tmp/$k/"
  tests=(zeros3.go ma69_test.go ma69_cold_test.go)
  if [[ ",$m," == *,restart,* ]]; then
    cp code/ma69_oracle_test.go "tmp/$k/"
    tests+=(ma69_oracle_test.go)
  fi
  (cd "tmp/$k"; go test -c -o engine.test "${tests[@]}")
done
