#!/bin/bash
set -eu
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
[[ "$(go version)" == 'go version go1.27.0 linux/amd64' ]] || exit 2
[[ "$(cat studies/2417/out-corrected-launch.txt)" == 'Go: Unknown option: version' ]] || exit 3
[[ ! -e studies/2417/out-corrected-resume-toolchain-20261227T2150/qualification.exit ]] || exit 0
flock /tmp/native-stage-0329.lock bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2417 '^TestBacklogSealedJournalParityPolicy2417$' producer_guard235_test.go owner_helpers1467_test.go studies/2417/out-corrected-resume-toolchain-20261227T2150 > studies/2417/out-corrected-resume-toolchain-20261227T2150-launch.txt 2>&1
