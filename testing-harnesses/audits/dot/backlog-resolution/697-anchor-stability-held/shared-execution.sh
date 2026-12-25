#!/bin/bash
W="$1";G="$2";D=/tmp/zs-owner163-reference-panel;B=/tmp/zs-owner163-reference-panel.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
# Only test-only references on exact unmodified owner engine are compiled together.
# No production patch is accumulated, and each study is run in a fresh process.
cmp "$D/zeros3.go" /tmp/zs-base163/zeros3.go || exit 1
{
 echo "Exact engine";git hash-object "$D/zeros3.go";sha256sum "$D/zeros3.go"
 echo "Test source identities";(cd "$D";sha256sum *_test.go)
 echo "Build command";"$G/go" version
} > "$W/shared-owner163-reference-build-receipt.txt"
(cd "$D";go test -c -o "$B" *.go)> "$W/shared-owner163-reference-build.txt" 2>&1;r=$?;echo "$r">"$W/shared-owner163-reference-build.exit"
if [ "$r" != 0 ];then exit "$r";fi
for N in 689 692 693 695 696 697;do
 case "$N" in
 689) P="$W/dcpsynth689-study";T=TestBacklogNativeDCPSynthesis689;export ZEROS3_BACKLOG_689_SOURCE="$W/fused684-study/qkv.safetensors";;
 692) P="$W/batchcut692-study";T=TestBacklogNativeManifestCuts692;export ZEROS3_BACKLOG_692_ROOT="$W";;
 693) P="$W/tsdbcache693-study";T=TestBacklogNativeTSDBPageGeometry693;;
 695) P="$W/wovenrange695-study";T=TestBacklogNativeCrossLayoutRange695;export ZEROS3_BACKLOG_695_DIR=/tmp/zs-qwen572;;
 696) P="$W/composemap696-study";T=TestBacklogNativeComposeMapped696;export ZEROS3_BACKLOG_696_ROOT="$W";;
 697) P="$W/packanchor697-study";T=TestBacklogNativePackAnchor697;export ZEROS3_BACKLOG_697_ROOT="$W";;
 esac
 cp "$W/shared-owner163-reference-build-receipt.txt" "$P/shared-build-receipt.txt"
 cp "$W/shared-owner163-reference-build.txt" "$P/build.txt";echo 0 > "$P/build.exit"
 echo "unit=$N start=$(date -u +%FT%TZ)"
 if [ "$N" = 693 ];then
  for f in thanos-v2 promtool-v2;do
   (cd "$D";GOGC=90 ZEROS3_BACKLOG_693_INDEX="$W/promtcs674-study/$f/index" "$B" -test.run "^$T$" -test.v -test.timeout=20m)> "$P/$f-panel.txt" 2>&1;r=$?;echo "$r">"$P/$f-panel.exit"
  done
 else
  (cd "$D";GOGC=90 "$B" -test.run "^$T$" -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit"
 fi
 echo "unit=$N terminal=$(date -u +%FT%TZ) r=$r"
done
