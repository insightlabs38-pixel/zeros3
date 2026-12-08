#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
test "$(cat ma673/run.exit)" = 0
mkdir -p ma675/tmp
avail=$(df -B1 --output=avail "$r" | tail -1);test "$avail" -ge $((2300*1024*1024)) || exit 4
export TMPDIR="$r/ma675/tmp" MA657_CORPUS="$r/lr330/corpus" MA649_LIVE_SEED="$r/ma649/live/seed" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma675/filesystem.txt
if grep -q 'fingerprint_changed=true' ma675/producer-closure-delta.log; then exit 4;fi
bash ma672/refresh-source.sh df55/zeros3.go ma675/source/zeros3.go >ma675/source-refresh.log
diff -u --label a/zeros3.go --label b/zeros3.go ma672/source/zeros3.go ma675/source/zeros3.go >ma675/ma675-from-ma672.patch || test $? = 1
(cd ma672/source;git apply --check "$r/ma675/ma675-from-ma672.patch")
(cd ma675/source;go test -race -v -run '^(TestDF45ProducerIdentity|TestDF55DeepVerifySeedsDiskCache|TestDF23DiskCacheRestart|TestMA666TailChargeInNativeStock|TestMA673ScratchDoesNotAliasReturnedPages|TestMA668GroupSigned|TestMA650VerifyFillsReopenedCacheAtPressure)$' -count=1)>ma675/qualification.log 2>&1
(cd ma675/source;go vet zeros3.go;go build -trimpath -o ../zeros3 zeros3.go)>ma675/standalone.log 2>&1
(cd ma675/source;sha256sum zeros3.go ../zeros3)>ma675/checksums.txt
