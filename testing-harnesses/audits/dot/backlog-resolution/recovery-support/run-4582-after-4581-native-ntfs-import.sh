#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4582/out/qualification.exit || exit 0
test "$(cat studies/4581/out/qualification.exit)" = 0
test "$(cat studies/4582/out/syntax.exit)" = 0
w=$(mktemp -d "$TMPDIR/ntfs4582.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4539/acquire.py "$base/zs-fs4539" >"$w/acquire.txt";cmp studies/4539/out/acquire.txt "$w/acquire.txt"
python studies/4552/restore.py "$w" "$base/zs-fs4539" >"$w/restore.txt";cmp studies/4552/out/restore.txt "$w/restore.txt"
export ZS4540_INPUT="$w/4540" ZS4542_INPUT="$w/4542" ZS4544_INPUT="$w/4544" ZS4547_INPUT="$w/4547" ZS4550_INPUT="$w/4550" ZS4553_INPUT="$w/public"
python studies/4541/reference.py "$ZS4540_INPUT" >"$w/4541.json";cmp studies/4541/out/result.json "$w/4541.json"
python studies/4543/reference.py "$ZS4542_INPUT" >"$w/4543.json";cmp studies/4543/out/result.json "$w/4543.json"
python studies/4545/reference.py "$ZS4544_INPUT" >"$w/4545.json";cmp studies/4545/out/result.json "$w/4545.json"
for n in 4540 4542 4547;do python studies/4548/reference.py "$w/$n" "$n" >"$w/root-$n.json";cmp studies/4548/out/$n.json "$w/root-$n.json";done
python studies/4551/reference.py "$ZS4550_INPUT" >"$w/4551.json";cmp studies/4551/out/result.json "$w/4551.json"
python studies/4553/acquire.py "$ZS4553_INPUT" >"$w/public-acquire.json";cmp studies/4553/out/acquire.txt "$w/public-acquire.json"
python studies/4554/reference.py "$base/zs-fs4539" "$ZS4553_INPUT" >"$w/public-ref.json";cmp studies/4554/out/result.json "$w/public-ref.json"
python studies/4555/reference.py "$ZS4553_INPUT" >"$w/public-tree.json";cmp studies/4555/out/result.json "$w/public-tree.json"
python studies/4580/reference.py "$ZS4553_INPUT" "$ZS4544_INPUT" >"$w/catalog.json";cmp studies/4580/out/result.json "$w/catalog.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/4546/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4549/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4552/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4556/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/4581/out/candidate.patch)
blob=$(cat studies/4581/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4582/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4582 '^(TestNTFS(Selected4546|RootIndex4549|AttributeList4552|DirectoryTree4556|StreamCatalog4581)|TestBacklogNativeNTFSBundle4582)$' producer_guard235_test.go owner_helpers1467_test.go studies/4582/out
