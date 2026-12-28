#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3310/out/qualification.exit;then exit 0;fi
test "$(cat studies/3297/out/qualification.exit)" = 0
test "$(sha256sum "$base/zs-alp-actual3175/airports.csv"|cut -d' ' -f1)" = caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3
bash recovery-support/qualify-independent-large-holdout-20261228.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3310 '^TestBacklogNativeRecoveryScopedCheck3310$' producer_guard235_test.go owner_helpers1467_test.go studies/3310/out
