#!/usr/bin/env bash
set -euo pipefail
# Run only in own local disposable scratch, exact DF239 source pinned.
r=$(realpath "$(dirname "$0")/../.."); cd "$r"
owner="${ZS_DF239_SOURCE:?provide exact DF239 source}"
test "$(git hash-object "$owner")" = 3f1561c4500a972652d94a89d621b5d12eca2a33
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4963/out/reference.exit || exit 0
w=$(mktemp -d "${TMPDIR:-/tmp}/recordbatch4963.XXXXXX");trap 'rm -rf "$w"' EXIT
cp "$owner" "$w/zeros3.go"
python studies/4963/instrument.py "$w/zeros3.go";cp studies/4963/reference_test.go "$w/"
export GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS="${GOMAXPROCS:-2}" GOGC="${GOGC:-35}"
set +e
(cd "$w";go test -v -run '^TestRecordBatchVerifiedLeaf4963$' zeros3.go reference_test.go)>studies/4963/out/reference.txt 2>studies/4963/out/reference-error.txt
x=$?; set -e; echo "$x" >studies/4963/out/reference.exit;exit "$x"
