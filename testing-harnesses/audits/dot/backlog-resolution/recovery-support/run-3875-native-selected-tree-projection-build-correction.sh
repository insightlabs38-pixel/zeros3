#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3875/out/qualification.exit;then exit 0;fi
test "$(cat studies/3847/out/qualification.exit)" = 0
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
mkdir -p "$base/zs-workset3718";python -I studies/3718/producer.py "$base" > "$base/zs-workset3718/reproduced.json";cmp studies/3718/out/fixture.json "$base/zs-workset3718/reproduced.json";cmp studies/3718/out/manifest.json "$base/zs-workset3718/manifest.json"
python studies/3875/materialize.py /tmp/zs-base235/zeros3.go
test "$(git hash-object studies/3875/native.patch)" = 42cb26671ffd4449fb730788d94cc5c31983aac4
cmp studies/3875/stock_oracle_test.go studies/3847/regression_test.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/3875 '^TestBacklogNative(DirectWorkset3847|ProjectAPI3864|ProjectLifecycle3864)$' producer_guard235_test.go owner_helpers1467_test.go studies/3875/out
