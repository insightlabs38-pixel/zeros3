#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
if test -f studies/3112/out/qualification.exit && test "$(cat studies/3112/out/qualification.exit)" = 0;then exit 0;fi
if test -f studies/3112/out/build.exit && ! grep -q 'failed to initialize build cache\|invalid go version\|unsupported' studies/3112/out/build.txt;then exit 1;fi
if test -d studies/3112/out;then mv studies/3112/out "studies/3112/out-environment-first-$(date -u +%Y%m%dT%H%M%S)";fi
mkdir -p studies/3112/out
# Geometry is independent source receipt, not a mutable build output.
if ! test -f studies/3112/out/geometry.json;then cp studies/3112/geometry.json studies/3112/out/geometry.json;fi
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3112 '^TestBacklogNativeCOGVersionHistory3112$' owner_helpers1467_test.go studies/3112/out >studies/3112/out-retry-launch.txt 2>&1
