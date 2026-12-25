#!/bin/bash
W="$1";G="$2";D=/tmp/zs-owner163-reference-panel2;B=/tmp/zs-owner163-reference-panel2.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
cmp "$D/zeros3.go" /tmp/zs-base163/zeros3.go || exit 1
{ echo "Exact unmodified engine";git hash-object "$D/zeros3.go";sha256sum "$D/zeros3.go";echo "Independent test sources";(cd "$D";sha256sum *_test.go);"$G/go" version; } > "$W/shared-owner163-reference2-build-receipt.txt"
(cd "$D";go test -c -o "$B" *.go)> "$W/shared-owner163-reference2-build.txt" 2>&1;r=$?;echo "$r">"$W/shared-owner163-reference2-build.exit"
if [ "$r" != 0 ];then exit "$r";fi
# Unmodified baseline plus test-only references, no production patches.
# Each test runs in its own fresh process, its data and receipt separately retained.
for N in 703 704 702;do
 case "$N" in
 703)P="$W/treejournal703-study";T=TestBacklogNativeTreeJournal703;export ZEROS3_BACKLOG_703_ROOT="$W";;
 704)P="$W/ckstream704-study";T=TestBacklogNativeCheckpointStream704;export ZEROS3_BACKLOG_704_BASE="$W/fused684-study/qkv.safetensors" ZEROS3_BACKLOG_704_INSTRUCT="$W/fused688-native/instruct-qkv.safetensors";;
 702)P="$W/canonicalweight702-study";T=TestBacklogNativeCanonicalWeights702;export ZEROS3_BACKLOG_702_ROOT="$W" ZEROS3_BACKLOG_702_TS=/tmp/zs-ts528-corpus;;
 esac
 cp "$W/shared-owner163-reference2-build-receipt.txt" "$P/shared-build-receipt.txt";cp "$W/shared-owner163-reference2-build.txt" "$P/build.txt";echo 0>"$P/build.exit"
 echo "unit=$N start=$(date -u +%FT%TZ)"
 (cd "$D";GOGC=90 "$B" -test.run "^$T$" -test.v -test.timeout=25m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit"
 echo "unit=$N terminal=$(date -u +%FT%TZ) r=$r"
done
