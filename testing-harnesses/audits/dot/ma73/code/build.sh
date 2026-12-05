#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for v in "$@"; do
 mkdir -p "tmp/$v" patches
 python3 code/candidates.py base/zeros3.go "tmp/$v/zeros3.go" "${v//-/,}"
 gofmt -w "tmp/$v/zeros3.go"
 cp code/ma73_test.go "tmp/$v/"
 if [[ "$v" != stock ]]; then diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "tmp/$v/zeros3.go" >"patches/$v.patch" || [ "$?" = 1 ]; fi
 (cd "tmp/$v"; go test -c -o engine.test zeros3.go ma73_test.go)
done
