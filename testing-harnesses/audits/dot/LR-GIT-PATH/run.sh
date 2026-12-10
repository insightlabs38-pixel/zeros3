#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
git --version >lr-git-path/raw/git-version.txt
if [ ! -f lr-git-path/fixtures.exit ];then
  python lr-git-path/fixtures.py >lr-git-path/raw/fixtures.log 2>&1
  echo 0 >lr-git-path/fixtures.exit.tmp
  mv lr-git-path/fixtures.exit.tmp lr-git-path/fixtures.exit
fi
sha256sum lr-git-path/data/*.pack >lr-git-path/raw/pack-checksums.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr-git-path/tmp"
cp ma879/pristine/{go.mod,zeros3.go,*_test.go} lr-git-path/src/
for f in curl nginx jq;do
 if [ -f "lr-git-path/$f.exit" ] && [ "$(cat "lr-git-path/$f.exit")" = 0 ]; then continue; fi
 r=0
 (cd lr-git-path/src;go test -short -run "^TestLRGitPathNativePrices$/$f$" -count=1 -v -timeout=210s)>"lr-git-path/raw/$f.log" 2>&1||r=$?
 printf '%s\n' "$r" >"lr-git-path/$f.exit.tmp"
 mv "lr-git-path/$f.exit.tmp" "lr-git-path/$f.exit"
done
