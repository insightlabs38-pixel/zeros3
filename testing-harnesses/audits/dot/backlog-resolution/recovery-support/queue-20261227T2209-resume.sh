#!/bin/bash
set -eu
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
[[ "$(go version)" == 'go version go1.27.0 linux/amd64' ]] || exit 2
flock /tmp/native-stage-0329.lock bash recovery-support/qualify-independent.sh studies/2478/final/zeros3.go a13170ee78caabd6fac47a111116d5ffca7b092e studies/2489 '^TestBacklogNativeCapturedOwnerCopies2489$' producer_guard235_test.go owner_helpers1467_test.go studies/2489/out-retry > studies/2489/out-retry-launch.txt 2>&1
