#!/bin/bash
set -euo pipefail
mkdir -p raw/direct
(cd variants/ring-direct; go test -c -o direct.test)
b=variants/ring-direct/direct.test
"$b" -test.run '^TestLR29Native$' -test.v -test.timeout=6m >raw/direct/primary.log
for h in http-fast http-dense;do
 LR29_HOLDOUT="$h" "$b" -test.run '^TestLR29Native$' -test.v -test.timeout=6m >"raw/direct/$h.log"
done
sha256sum variants/ring-direct/{zeros3.go,direct.test} >raw/direct/identity.sha256
