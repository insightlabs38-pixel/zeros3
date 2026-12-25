#!/bin/bash
W="$1";G="$2";N="$3";export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
case "$N" in
677)P="$W/woven677-study";D=/tmp/zs-woven677-src;testname=TestBacklogNativeWovenCoverage677;export ZEROS3_BACKLOG_677_MODEL=/tmp/zs-qwen572/base-subset.safetensors;;
679)P="$W/wovenresidual679-study";D=/tmp/zs-wovenresidual679-src;testname=TestBacklogNativeCrossLayoutResidual679;export ZEROS3_BACKLOG_679_DIR=/tmp/zs-qwen572;;
681)P="$W/compose681-study";D=/tmp/zs-compose681-src;testname=TestBacklogNativeComposeToVolume681;export ZEROS3_BACKLOG_681_ROOT="$W";;
683)P="$W/tsdbcache683-study";D=/tmp/zs-tsdbcache683-src;testname=TestBacklogNativeTSDBPageCache683;;
684)P="$W/fused684-study";D=/tmp/zs-fused684-src;testname=TestBacklogNativeFusedLayouts684;export ZEROS3_BACKLOG_684_SOURCE="$P/qkv.safetensors";;
686)P="$W/remote-return686-study";D=/tmp/zs-remote-return686-src;testname=TestBacklogNativeRemoteReturning686;export ZEROS3_BACKLOG_686_ROOT="$W";;
687)P="$W/treeflush687-study";D=/tmp/zs-treeflush687-src;testname=TestBacklogNativeTreeFlushCost687;export ZEROS3_BACKLOG_687_ROOT="$W";;
689)P="$W/dcpsynth689-study";D=/tmp/zs-dcpsynth689-src;testname=TestBacklogNativeDCPSynthesis689;export ZEROS3_BACKLOG_689_SOURCE="$W/fused684-study/qkv.safetensors";;
690)P="$W/volpipe690-study";D=/tmp/zs-volpipe690-src;testname=TestBacklogNativeVolumePipeline690;export ZEROS3_BACKLOG_690_ROOT="$W";;
692)P="$W/batchcut692-study";D=/tmp/zs-batchcut692-src;testname=TestBacklogNativeManifestCuts692;export ZEROS3_BACKLOG_692_ROOT="$W";;
693)P="$W/tsdbcache693-study";D=/tmp/zs-tsdbcache693-src;testname=TestBacklogNativeTSDBPageGeometry693;;
695)P="$W/wovenrange695-study";D=/tmp/zs-wovenrange695-src;testname=TestBacklogNativeCrossLayoutRange695;export ZEROS3_BACKLOG_695_DIR=/tmp/zs-qwen572;;
696)P="$W/composemap696-study";D=/tmp/zs-composemap696-src;testname=TestBacklogNativeComposeMapped696;export ZEROS3_BACKLOG_696_ROOT="$W";;
697)P="$W/packanchor697-study";D=/tmp/zs-packanchor697-src;testname=TestBacklogNativePackAnchor697;export ZEROS3_BACKLOG_697_ROOT="$W";;
698)P="$W/slicereentry698-study";D=/tmp/zs-slicereentry698-src;testname=TestBacklogNativeSliceReentry698;export ZEROS3_BACKLOG_698_ROOT="$W";;
701)P="$W/nativecut701-study";D=/tmp/zs-nativecut701-src;testname=TestBacklogNativeWarmManifestCuts701;export ZEROS3_BACKLOG_701_ROOT="$W";;
702)P="$W/canonicalweight702-study";D=/tmp/zs-canonicalweight702-src;testname=TestBacklogNativeCanonicalWeights702;export ZEROS3_BACKLOG_702_ROOT="$W" ZEROS3_BACKLOG_702_TS=/tmp/zs-ts528-corpus;;
703)P="$W/treejournal703-study";D=/tmp/zs-treejournal703-src;testname=TestBacklogNativeTreeJournal703;export ZEROS3_BACKLOG_703_ROOT="$W";;
704)P="$W/ckstream704-study";D=/tmp/zs-ckstream704-src;testname=TestBacklogNativeCheckpointStream704;export ZEROS3_BACKLOG_704_BASE="$W/fused684-study/qkv.safetensors" ZEROS3_BACKLOG_704_INSTRUCT="$W/fused688-native/instruct-qkv.safetensors";;
705)P="$W/vollayer705-study";D=/tmp/zs-vollayer705-src;testname=TestBacklogNativeVolumeLayer705;export ZEROS3_BACKLOG_705_ROOT="$W";;
706)P="$W/tsdbdecode706-study";D=/tmp/zs-tsdbdecode706-src;testname=TestBacklogNativeTSDBDecode706;;
709)P="$W/canonicalbound709-study";D=/tmp/zs-canonicalbound709-src;testname=TestBacklogNativeCanonicalBound709;export ZEROS3_BACKLOG_709_ROOT="$W" ZEROS3_BACKLOG_709_TS=/tmp/zs-ts528-corpus;;
713)P="$W/onlineborrow713-study";D=/tmp/zs-onlineborrow713-src;testname=TestBacklogNativeOnlineBorrow713;export ZEROS3_BACKLOG_713_ROOT="$W";;
*)echo "unknown unit";exit 2;;
esac
B="/tmp/zs-owner163-reference-$N.test"
echo "unit=$N start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then
 if [ "$N" = 683 ] || [ "$N" = 693 ] || [ "$N" = 706 ];then
  for f in thanos-v2 promtool-v2;do
   (cd "$D";GOGC=90 env "ZEROS3_BACKLOG_${N}_INDEX=$W/promtcs674-study/$f/index" "$B" -test.run "^$testname$" -test.v -test.timeout=20m)> "$P/$f-panel.txt" 2>&1;r=$?;echo "$r">"$P/$f-panel.exit";if [ "$r" != 0 ];then break;fi
  done
 else
  (cd "$D";GOGC=90 "$B" -test.run "^$testname$" -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit"
 fi
fi
echo "unit=$N terminal=$(date -u +%FT%TZ) r=$r";exit "$r"
