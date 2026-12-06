#!/usr/bin/env bash
set -euo pipefail
p=$1; shift
for v in "$@"; do
 (cd "$p/$v"; go test -c -o "$p/$v.test" zeros3.go *_test.go) > "$p/$v.compile" 2>&1
 "$p/$v.test" -test.v -test.run '^TestMA110(Corpus|Synthetic|EH|TokenClasses)$' > "$p/$v.proof"
done
