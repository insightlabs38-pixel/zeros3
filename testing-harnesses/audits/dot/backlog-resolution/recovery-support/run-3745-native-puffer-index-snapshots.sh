#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3745/out/qualification.exit;then exit 0;fi
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
for f in manifest holdout native-fixture;do if ! test -f "studies/3744/out/$f.json";then gzip -dc "studies/3744/out/$f.json.gz" > "studies/3744/out/$f.json";fi;done
python studies/3744/export_native.py studies/3744/out/manifest.json studies/3744/out/holdout.json "$base" > studies/3745/out/reproduced.json
cmp studies/3744/out/native-fixture.json studies/3745/out/reproduced.json
bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go "$blob" studies/3745 '^TestBacklogNativePufferIndexSnapshots3745$' owner_helpers1467_test.go studies/3745/out
