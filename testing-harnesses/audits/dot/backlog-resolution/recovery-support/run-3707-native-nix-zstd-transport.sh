#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3707/out/qualification.exit;then exit 0;fi
for n in 3553 3558 3573 3621;do test -f studies/$n/out/qualification.exit && test "$(cat studies/$n/out/qualification.exit)" = 0 || exit 0;done
w=$(mktemp -d "$TMPDIR/nix-zstd3707.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/zstd" "$w/transport"
cp /tmp/zs-base235/zeros3.go "$w/zstd/zeros3.go";cp /tmp/zs-base235/zeros3.go "$w/transport/zeros3.go"
for n in 3553 3558;do (cd "$w/transport";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch);test "$(git hash-object "$w/transport/zeros3.go")" = "$(cat studies/$n/out/final-engine.txt)";done
for n in 3573 3621;do (cd "$w/zstd";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch);test "$(git hash-object "$w/zstd/zeros3.go")" = "$(cat studies/$n/out/final-engine.txt)";done
python - "$w" <<'PY'
import hashlib,pathlib,sys
w=pathlib.Path(sys.argv[1]);source=w/'zstd/zeros3.go';target=w/'transport/zeros3.go'
b=source.read_bytes();start=b.index(b'// zstdDecodeContextReader bounds cancellation checks');suffix=b[start:]
assert suffix.count(b'func decodeZstdStream(')==1 and b'type NixNarInfo' not in suffix
t=target.read_bytes();assert b'func decodeZstdStream(' not in t
target.write_bytes(t+b'\n'+suffix)
print('exact appended independent stream declarations',len(suffix),hashlib.sha256(suffix).hexdigest())
PY
blob=$(git hash-object "$w/transport/zeros3.go");printf '%s\n' "$blob" > studies/3707/out/composed-engine.txt
bash recovery-support/restore-nix-cache3550.sh
if ! test -f "$base/zs-nar3543/zst3551/holdout-pipe-a.zst";then python studies/3551/producer.py "$base" >"$w/producers3551.json";cmp studies/3551/out/result.json "$w/producers3551.json";fi
python studies/3707/materialize.py "$w/transport/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/transport/zeros3.go" "$blob" studies/3707 '^TestBacklogNativeNixTransport3707$' producer_guard235_test.go owner_helpers1467_test.go studies/3707/out
