#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
w=$1
mkdir -p "$w/xz" "$w/transport"
cp /tmp/zs-base235/zeros3.go "$w/xz/zeros3.go";cp /tmp/zs-base235/zeros3.go "$w/transport/zeros3.go"
for n in 3553 3558;do (cd "$w/transport";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch);test "$(git hash-object "$w/transport/zeros3.go")" = "$(cat studies/$n/out/final-engine.txt)";done
(cd "$w/xz";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3696/out/candidate.patch);test "$(git hash-object "$w/xz/zeros3.go")" = "$(cat studies/3696/out/final-engine.txt)"
python - "$w" <<'PY'
import hashlib,pathlib,sys
w=pathlib.Path(sys.argv[1]);source=w/'xz/zeros3.go';target=w/'transport/zeros3.go'
b=source.read_bytes();start=b.index(b'// Checked single-stream XZ with default-property');suffix=b[start:]
assert suffix.count(b'func DecodeXZSingleStream(')==1 and b'type NixNarInfo' not in suffix
t=target.read_bytes();assert b'func DecodeXZSingleStream(' not in t and b'"hash/crc64"' not in t
assert b'"hash/crc64"' in b
target.write_bytes(t.replace(b'\t"hash/crc32"\n',b'\t"hash/crc32"\n\t"hash/crc64"\n',1)+b'\n'+suffix)
print('exact appended checked XZ declarations',len(suffix),hashlib.sha256(suffix).hexdigest())
PY
