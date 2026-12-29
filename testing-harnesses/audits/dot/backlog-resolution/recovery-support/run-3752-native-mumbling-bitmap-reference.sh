#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3752/out/qualification.exit;then exit 0;fi
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
sha256sum -c studies/3751/out/fixture.sha256
# Archive generated in own prior receipt, not external untrusted path input.
mkdir -p "$base/zs-mumbling3751";tar -xzf studies/3751/out/native-fixture.tar.gz -C "$base/zs-mumbling3751"
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go "$blob" studies/3752 '^TestBacklogNativeMumbling3752$' owner_helpers1467_test.go studies/3752/out
