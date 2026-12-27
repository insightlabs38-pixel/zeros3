#!/bin/bash
set -eu
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp ZEROS3_2505_SFDISK=/tmp/zs-resume/studies/1671/tools/extract/usr/sbin/sfdisk LD_LIBRARY_PATH=/tmp/zs-resume/studies/1671/tools/extract/usr/lib/x86_64-linux-gnu
[[ "$(go version)" == 'go version go1.27.0 linux/amd64' ]] || exit 2
flock /tmp/native-stage-0329.lock bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2505 '^TestBacklogVolumeRangeProtection2505$' owner_helpers1467_test.go studies/2505/out > studies/2505/out-launch.txt 2>&1
