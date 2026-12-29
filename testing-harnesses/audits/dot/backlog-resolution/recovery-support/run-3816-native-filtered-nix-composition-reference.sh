#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3774/out/qualification.exit;then exit 0;fi
for n in 3721 3771;do test -f studies/$n/out/qualification.exit && test "$(cat studies/$n/out/qualification.exit)" = 0 || exit 0;done
w=$(mktemp -d "$TMPDIR/nix-filter3774.XXXXXX");trap 'rm -rf "$w"' EXIT
bash recovery-support/compose-3721-exact-xz.sh "$w"
(cd "$w/transport";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3721/out/candidate.patch)
test "$(git hash-object "$w/transport/zeros3.go")" = "$(cat studies/3721/out/final-engine.txt)"
cp "$w/xz/zeros3.go" "$w/old.go"
mkdir "$w/final";cp "$w/old.go" "$w/final/zeros3.go"
(cd "$w/final";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3771/out/candidate.patch)
test "$(git hash-object "$w/final/zeros3.go")" = "$(cat studies/3771/out/final-engine.txt)"
(cd "$w/xz";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3771/native.patch)
test "$(git hash-object "$w/xz/zeros3.go")" = "$(cat studies/3771/out/pre-engine.txt)"
python - "$w" <<'PY'
import pathlib,sys
w=pathlib.Path(sys.argv[1]);a=(w/'old.go').read_bytes();b=(w/'xz/zeros3.go').read_bytes();f=(w/'final/zeros3.go').read_bytes();p=w/'transport/zeros3.go';c=p.read_bytes()
key=b'// Checked single-stream XZ with default-property'
ia=a.index(key);ib=b.index(key);ic=f.index(key);assert a[:ia]==b[:ib] and b[ib:]==f[ic:]
old=a[ia:];new=b[ib:];assert c.count(old)==1 and c.count(b'func (s *Store) VolumeImportNixTransport(')==1
p.write_bytes(c.replace(old,new,1))
PY
blob=$(git hash-object "$w/transport/zeros3.go");test "$blob" = 777cfb13a6fb8364f1e1ef21c8763ccfd1c22b84;echo "$blob" >studies/3774/out/composed-engine.txt
bash recovery-support/restore-queued-xz-reference-fixtures.sh nar
python studies/3774/producer.py "$base" >"$w/producer.json";cmp studies/3774/out/result.json "$w/producer.json"
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/transport/zeros3.go" "$blob" studies/3774 '^TestBacklogNativeNixFilteredTransport3774$' owner_helpers1467_test.go studies/3774/out
