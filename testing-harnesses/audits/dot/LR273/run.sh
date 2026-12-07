#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/lr273"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native"
test -s "$o/native/zeros3.go" || cp -al "$d/ma541/native/." "$o/native/"
cd "$o/native";sha256sum -c "$d/ma541/raw/source.sha256"
cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/lr273-untimed-pack-proof-extents.patch"
git apply --no-index "$o/code/lr273-untimed-pack-proof-extents.patch"
sha256sum zeros3.go >"$o/raw/source.sha256"
cp "$o/code/lr273_pack_proof_roles_linux_test.go" .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local LR273_INPUTS="$d/lr254/input" LR273_TRACE="$o/raw/extents.tsv"
"$d/toolchain/go/bin/go" test -run '^TestLR273PackProofRoleTrace$' -test.v -count=1 > "$o/raw/exact.log" 2>&1
python3 "$o/code/summarize.py" "$o/raw/extents.tsv" >"$o/raw/summary.tsv"
