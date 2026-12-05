#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for k in "$@"; do
  mkdir -p "tmp/$k" patches
  m=$k
  [[ "$k" != combined ]] || m=tail,append,seal,filter,compact,history,reuse
  [[ "$k" != full ]] || m=tail,append,seal,filter,compact,history,reuse,density
  [[ "$k" != selected ]] || m=tail,append,seal,filter,compact,history,density
  python3 code/candidates.py base/zeros3.go "tmp/$k/zeros3.go" "$m"
  gofmt -w "tmp/$k/zeros3.go"
  if [[ "$k" != stock ]]; then diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "tmp/$k/zeros3.go" >"patches/$k.patch" || [ "$?" = 1 ]; fi
  python3 code/instrument.py "tmp/$k/zeros3.go"
  cp code/{ma68_native_test.go,ma68_dense_test.go} "tmp/$k/"
  ( cd "tmp/$k"; go test -c -o engine.test zeros3.go ma68_native_test.go ma68_dense_test.go )
done
