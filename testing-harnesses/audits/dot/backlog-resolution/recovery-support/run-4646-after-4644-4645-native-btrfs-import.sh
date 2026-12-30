#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4646/out/qualification.exit || exit 0
for n in 4633 4635 4644 4645;do test "$(cat "studies/$n/out/qualification.exit")" = 0;done
test "$(cat studies/4646/out/syntax.exit)" = 0
w=$(mktemp -d "$TMPDIR/btrfs4646.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4630_INPUT="$base/zs-btrfs4630"
unset ZS4635_ZLIB_ONLY
for p in zlib-single zstd-dup;do if test ! -f "$ZS4630_INPUT/$p/source.btrfs";then python studies/4630/restore.py "$ZS4630_INPUT" >"$w/restore.txt";cmp studies/4630/out/restore.txt "$w/restore.txt";break;fi;done
python studies/4647/reference.py "$ZS4630_INPUT" >"$w/reference.json";cmp studies/4647/out/result.json "$w/reference.json"
# Explicit named prerequisites: verify every exact accepted standalone identity.
# The only newly materialized production patch is this importer.
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4633/out/candidate.patch)
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/4633/out/final-engine.txt)"
mkdir "$w/namespace";cp "$w/zeros3.go" "$w/namespace/zeros3.go"
(cd "$w/namespace";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4645/out/candidate.patch)
test "$(git hash-object "$w/namespace/zeros3.go")" = "$(cat studies/4645/out/final-engine.txt)"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4635/out/candidate.patch)
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/4635/out/final-engine.txt)"
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4644/out/candidate.patch)
test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/4644/out/final-engine.txt)"
python - "$w/namespace/zeros3.go" "$w/zeros3.go" <<'PY'
import pathlib,sys
namespace=pathlib.Path(sys.argv[1]);target=pathlib.Path(sys.argv[2]);suffix='\n'+pathlib.Path('studies/4645/implementation.go.txt').read_text().strip()+'\n';assert namespace.read_text().endswith(suffix)
with target.open('a') as f:f.write(suffix)
PY
blob=$(git hash-object "$w/zeros3.go");printf "4633 %s\n4635 %s\n4644 %s\n4645 %s\nnamed-parent %s\n" "$(cat studies/4633/out/final-engine.txt)" "$(cat studies/4635/out/final-engine.txt)" "$(cat studies/4644/out/final-engine.txt)" "$(cat studies/4645/out/final-engine.txt)" "$blob" >studies/4646/out/named-parent.txt
python studies/4646/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4646 '^TestNativeBtrfsImport4646$' producer_guard235_test.go owner_helpers1467_test.go studies/4646/out
