#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
git --version >lr-git-semantic/raw/git-version.txt
if [ ! -f lr-git-semantic/fixtures.exit ];then
  python lr-git-semantic/variants.py >lr-git-semantic/raw/fixtures.log 2>&1
  echo 0 >lr-git-semantic/fixtures.exit.tmp
  mv lr-git-semantic/fixtures.exit.tmp lr-git-semantic/fixtures.exit
fi
sha256sum lr-git-semantic/data/*.pack >lr-git-semantic/raw/pack-checksums.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr-git-semantic/tmp"
cp ma879/pristine/{go.mod,zeros3.go,*_test.go} lr-git-semantic/src/
for f in curl nginx jq;do
 if [ -f "lr-git-semantic/$f.exit" ] && [ "$(cat "lr-git-semantic/$f.exit")" = 0 ]; then continue; fi
 r=0
 (cd lr-git-semantic/src;go test -short -run "^TestLRGitSemantic$/$f$" -count=1 -v -timeout=210s)>"lr-git-semantic/raw/$f.log" 2>&1||r=$?
 printf '%s\n' "$r" >"lr-git-semantic/$f.exit.tmp"
 mv "lr-git-semantic/$f.exit.tmp" "lr-git-semantic/$f.exit"
done
