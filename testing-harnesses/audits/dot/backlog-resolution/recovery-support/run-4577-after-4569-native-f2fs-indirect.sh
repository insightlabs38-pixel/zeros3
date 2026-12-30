#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4577/out/qualification.exit || exit 0
test "$(cat studies/4569/out/qualification.exit)" = 0
test "$(cat studies/4577/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/f2fs4577.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4539/acquire.py "$base/zs-fs4539" >"$w/acquire.txt";cmp studies/4539/out/acquire.txt "$w/acquire.txt"
python studies/4569/restore.py "$w" >"$w/restore.txt";cmp studies/4569/out/restore.txt "$w/restore.txt"
mkdir "$w/indirect";cat studies/4575/fixtures/*.part-* | gzip -dc >"$w/indirect/indirect.f2fs"
python studies/4576/reference.py "$w/indirect" "$base/zs-fs4539" >"$w/indirect.json";cmp studies/4576/out/result.json "$w/indirect.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4569/out/candidate.patch)
blob=$(cat studies/4569/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4577/materialize.py "$w/zeros3.go"
export ZS4566_INPUT="$w" ZS4575_INPUT="$w/indirect"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4577 '^TestF2FS(Selected4569|Indirect4577)$' producer_guard235_test.go owner_helpers1467_test.go studies/4577/out
