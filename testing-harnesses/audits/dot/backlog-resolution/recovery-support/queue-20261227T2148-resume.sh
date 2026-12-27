#!/bin/bash
set -eu
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
[[ "$(go version)" == 'go version go1.27.0 linux/amd64' ]] || exit 2
flock /tmp/native-stage-0329.lock bash recovery-support/qualify-reference.single-20261226T1617.sh studies/2483/final/zeros3.go bdb95283399e08c02cd2fa54faf9956ca1abce80 studies/2487 '^TestBacklogScopeHistoryPending2487$' owner_helpers1467_test.go studies/2487/out > studies/2487/out-launch.txt 2>&1
