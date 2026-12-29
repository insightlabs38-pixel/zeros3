#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3644/out/qualification.exit;then exit 0;fi
root="$base/zs-dot.xdz0Ui/resume0216";mkdir -p "$root/ma4138" "$root/ma4012"
cp studies/3644/fixtures.json "$root/ma4138/manifest.json";cp studies/3644/reacquire-common.py "$root/ma4138/acquire.py";cp studies/3644/reacquire-roslyn.py "$root/ma4012/acquire.py"
python "$root/ma4138/acquire.py";python "$root/ma4012/acquire.py"
python studies/3644/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/3644 '^TestBacklogNative(PrivateSpool|PrivateSpoolFault|CLRKeyRun)3644$' producer_guard235_test.go owner_helpers1467_test.go studies/3644/out
