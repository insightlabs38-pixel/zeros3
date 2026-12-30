#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4574/out/qualification.exit || exit 0
test "$(cat studies/4573/out/qualification.exit)" = 0
test "$(cat studies/4574/out/syntax.exit)" = 0
w=$(mktemp -d "$TMPDIR/f2fs4569.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4539/acquire.py "$base/zs-fs4539" >"$w/acquire.txt";cmp studies/4539/out/acquire.txt "$w/acquire.txt"
python studies/4569/restore.py "$w" >"$w/restore.txt";cmp studies/4569/out/restore.txt "$w/restore.txt"
python studies/4567/reference.py "$base/zs-fs4539" "$w" >"$w/external.json";cmp studies/4567/out/result.json "$w/external.json"
python studies/4568/reference.py "$w" >"$w/independent.json";cmp studies/4568/out/result.json "$w/independent.json"
python studies/4570/reference.py "$w" >"$w/tree.json";cmp studies/4570/out/result.json "$w/tree.json"
python studies/4572/reference.py "$w" >"$w/plan.json";cmp studies/4572/out/result.json "$w/plan.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4569/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4571/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4573/out/candidate.patch)
blob=$(cat studies/4573/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4574/materialize.py "$w/zeros3.go"
export ZS4566_INPUT="$w"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4574 '^(TestF2FS(Selected4569|DirectoryTree4571|FileTreePlan4573)|TestBacklogNativeF2FSImport4574)$' producer_guard235_test.go owner_helpers1467_test.go studies/4574/out
