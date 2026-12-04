#!/usr/bin/env bash
set -euo pipefail
g=$(command -v "${GO:-go}")
export PATH="$(dirname "$g"):$PATH" GOMAXPROCS=4
r=$PWD;n=$(realpath "$1")
features=probe,noroot,gate,fifo,queue
python3 code/variants.py zeros3.go "$features" > variants/core.go
gofmt -w variants/core.go
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go variants/core.go > patches/core.patch || [[ $? == 1 ]]
p=$(mktemp -d "$r/variants/core-verify.XXXX")
cp zeros3.go "$p/zeros3.go"
(cd "$p";git apply --check "$r/patches/core.patch";git apply "$r/patches/core.patch")
cmp "$p/zeros3.go" "$r/variants/core.go"
rm "$p/zeros3.go";rmdir "$p"
python3 - "$r" "$n" <<'PY' > variants/core.json
import json,sys
r,n=sys.argv[1:]
print(json.dumps(dict(Replace={n+'/zeros3.go':r+'/variants/core.go',n+'/ma32_test.go':r+'/code/ma32_test.go',n+'/ma32_queue_test.go':r+'/code/queue_test.go'})))
PY
(cd "$n";"$g" test -overlay="$r/variants/core.json" -count=1 -v -run '^(TestMA32.*|TestP4Deferred(CoalescesIdenticalContent|ShutdownAbandonsWorkWithoutLeaks|ConcurrentWritersRace)|TestC11BackgroundYield|TestB8ZipExact|TestRepS3TranscriptIdenticalInEveryMode)$' .) > raw/core-tests.log 2>&1
"$g" build -o variants/core-standalone variants/core.go
printf '%s\n' "$features" > raw/core-features.txt
sha256sum variants/core.go patches/core.patch > raw/core-digests.txt
echo MA32_CORE_PASS
