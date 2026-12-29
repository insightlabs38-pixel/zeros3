#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3687/out/qualification.exit;then exit 0;fi
for n in 3553 3564 3546;do test "$(cat studies/$n/out/qualification.exit)" = 0;done
w=$(mktemp -d "$TMPDIR/nix3687.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3553/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3564/out/candidate.patch)
test "$(git hash-object "$w/zeros3.go")" = 7aad3b0e2e2fe0989d78f6ba6538626a9267c1c1
python studies/3687/compose.py "$w/zeros3.go"
blob=$(git hash-object "$w/zeros3.go");test "$blob" = 23755eddd82a1cc9b6fd7caa9cb23f4ed4b00faf
bash recovery-support/restore-nar3543.sh
if ! python - <<'CHECK'
import json,pathlib
assert all(pathlib.Path(r['store_path']).exists() for r in json.load(open('studies/3563/out/result.json')))
CHECK
then
 bash recovery-support/restore-nix-cache3550.sh
 python studies/3555/producer.py "$base" >"$w/diamond.json";cmp studies/3555/out/result.json "$w/diamond.json"
 python studies/3563/reference.py "$base" >"$w/ca.json";cmp studies/3563/out/result.json "$w/ca.json"
fi
python studies/3686/producer.py "$base" >"$w/producer.json";cmp studies/3686/out/result.json "$w/producer.json"
python studies/3687/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3687 '^TestBacklogNativeNixCanonicalCA3687$' producer_guard235_test.go owner_helpers1467_test.go studies/3687/out
