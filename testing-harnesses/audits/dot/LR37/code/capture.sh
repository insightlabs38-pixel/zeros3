#!/bin/bash
set -euo pipefail
repo=${1:?repo}
cohort=${2:-small}
case "$cohort" in
 small) mask="^TestLR37Capture$/^(df24|text|json|binary|entropy|ladder)$"; count=6;;
 wide) mask="^TestLR37Capture$/-wide$"; count=5;;
 *) exit 2;;
esac
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full raw tmp captures
if [ ! -f full/zeros3_test.go ];then
 git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '_test.go$')|tar -xf - -C full
fi
cp base/zeros3.go full/zeros3.go
cp code/capture_test.go full/lr37_capture_test.go
(cd full; go test -c -o "../tmp/capture.test")
LR37_CAPTURE="$PWD/captures" tmp/capture.test -test.v -test.count=1 -test.run "$mask" -test.timeout 7m >"raw/capture-$cohort.txt" 2>&1
grep -oE 'LR37CAP .*' "raw/capture-$cohort.txt" >"raw/captures-$cohort.tsv"
test "$(wc -l <"raw/captures-$cohort.tsv")" = "$count"
