#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3523/out/qualification.exit;then exit 0;fi
test -f studies/3513/out/qualification.exit && test "$(cat studies/3513/out/qualification.exit)" = 0 || exit 0
w=$(mktemp -d /tmp/zs-squashfs-xz3523.XXXXXX);trap 'rm -rf "$w"' EXIT;cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3513/out/candidate.patch);blob=$(cat studies/3513/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
bash recovery-support/restore-squashfs3511.sh
d="$base/zs-squashfs3511"
if ! test -f "$d/xz-sparse64k-a.sqfs";then
 LD_LIBRARY_PATH="$d/root/usr/lib/x86_64-linux-gnu" "$d/root/usr/bin/mksquashfs" "$base/zs-erofs3448/hybrid3495-holdout" "$d/xz-sparse64k-a.sqfs" -noappend -processors 1 -all-root -mkfs-time 1610000000 -all-time 1610000000 -no-progress -quiet -comp xz -b 65536
fi
python - "$d" <<'PY2'
import pathlib,json,hashlib,sys
d=pathlib.Path(sys.argv[1]);x=next(x for x in json.load(open('studies/3518/out/result.json'))['rows']if x['name']=='xz-sparse64k');assert hashlib.sha256((d/'xz-sparse64k-a.sqfs').read_bytes()).hexdigest()==x['wire_sha']
PY2
python studies/3523/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-20261228.sh "$w/zeros3.go" "$blob" studies/3523 '^(TestBacklogNativeSquashFS3523|TestBacklogNativeSquashXZStreams3523)$' producer_guard235_test.go owner_helpers1467_test.go studies/3523/out
