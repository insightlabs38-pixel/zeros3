#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
if test -f studies/3103/out/qualification.exit;then exit 0;fi
if test -f studies/3103/out/build.exit;then
 if grep -q 'failed to initialize build cache' studies/3103/out/build.txt;then mv studies/3103/out studies/3103/out-environment-fail;else exit 1;fi
fi
mkdir -p studies/3103/out
bash recovery-support/qualify-independent-large-holdout-20261228.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3103 '^TestBacklogNativeTileDB(GenericCuts3080|HighEntropyFallback3103|CompressedHistory3103)$' producer_guard235_test.go owner_helpers1467_test.go studies/3103/out >studies/3103/out-retry-launch.txt 2>&1
