#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
sha256sum -c lr-git-path/raw/pack-checksums.txt >lr-git-header/raw/original-pins.txt
sha256sum -c lr-git-semantic/raw/pack-checksums.txt >lr-git-header/raw/drift-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr-git-header/tmp"
cp ma879/pristine/{go.mod,zeros3.go,*_test.go} lr-git-header/src/
for f in curl nginx jq;do
 if [ -f "lr-git-header/$f.exit" ] && [ "$(cat "lr-git-header/$f.exit")" = 0 ]; then continue; fi
 r=0
 (cd lr-git-header/src;go test -short -run "^TestLRGitHeader$/$f$" -count=1 -v -timeout=210s)>"lr-git-header/raw/$f.log" 2>&1||r=$?
 printf '%s\n' "$r" >"lr-git-header/$f.exit.tmp"
 mv "lr-git-header/$f.exit.tmp" "lr-git-header/$f.exit"
done
