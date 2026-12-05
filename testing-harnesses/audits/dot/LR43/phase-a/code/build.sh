#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for v in "$@"; do
  mkdir -p "tmp/$v" patches
  mode=${v%-clip}
  [[ "$mode" != "$v" ]] || mode=$v
  python3 code/candidates.py base/zeros3.go "tmp/$v/zeros3.go" "$mode"
  if [[ "$v" == *-clip ]]; then
    ( cd "tmp/$v"; patch --batch -p1 <../../code/ma67-range.patch; patch --batch -p1 <../../code/ma69-clip.patch )
  fi
  gofmt -w "tmp/$v/zeros3.go"
  if [[ "$v" != stock ]]; then diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "tmp/$v/zeros3.go" >"patches/$v.patch" || [ "$?" = 1 ]; fi
  cp code/lr43_test.go "tmp/$v/"
  (cd "tmp/$v"; go test -c -o engine.test zeros3.go lr43_test.go)
done
