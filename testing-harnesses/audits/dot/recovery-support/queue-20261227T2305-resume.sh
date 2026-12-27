#!/bin/bash
set -eu
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
[[ "$(go version)" == 'go version go1.27.0 linux/amd64' ]] || exit 2
flock /tmp/native-stage-0329.lock bash recovery-support/qualify-independent.sh studies/2437/final/zeros3.go 69c9ac689d7bb5fa1e893352c2350e50288a561a studies/2501 '^TestBacklogNativeRecallGroup2501$' producer_guard235_test.go owner_helpers1467_test.go studies/2501/out > studies/2501/out-launch.txt 2>&1
