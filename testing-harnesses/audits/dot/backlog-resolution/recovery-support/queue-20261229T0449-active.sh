#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
if ! test -f studies/3502/out/qualification.exit;then
 (flock 9; bash recovery-support/resume-native-race-verified-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3502 '^TestBacklogNativeFSVerity3502$' producer_guard235_test.go owner_helpers1467_test.go studies/3502/out) 9>/tmp/native-stage-0329.lock || echo '3502 retained prefix unavailable or failed; continue unaffected work'
fi
bash recovery-support/queue-20261229T0437-active.sh
bash recovery-support/run-3528-after-3502.sh || true
bash recovery-support/run-3532-native-sif.sh || true
