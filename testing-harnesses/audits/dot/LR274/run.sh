#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/lr274"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native" "$o/owned-ext4-temp"
test "$(stat -f -c %T "$o/owned-ext4-temp")" = ext2/ext3
test -s "$o/native/zeros3.go" || cp -al "$d/ma541/native/." "$o/native/"
cd "$o/native";sha256sum -c "$d/ma541/raw/source.sha256"
cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/lr273-untimed-pack-proof-extents.patch"
git apply --no-index "$o/code/lr273-untimed-pack-proof-extents.patch"
sha256sum zeros3.go >"$o/raw/source.sha256"
cp "$o/code/"*.go .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR273_INPUTS="$d/lr254/input" TMPDIR="$o/owned-ext4-temp"
"$d/toolchain/go/bin/go" test -v -run '^TestLR274PhaseReadAccounting$' -count=1 >"$o/raw/phase.log" 2>&1
