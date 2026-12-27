#!/bin/bash
set -eu
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
[[ "$(go version)" == 'go version go1.27.0 linux/amd64' ]] || exit 2
flock /tmp/native-stage-0329.lock bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2499 '^TestBacklogRecoveryOwnerInventory2499$' producer_guard235_test.go owner_helpers1467_test.go studies/2499/out > studies/2499/out-launch.txt 2>&1
