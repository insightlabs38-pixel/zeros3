#!/usr/bin/env bash
set -euo pipefail
bin=$1
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
store="$dir/store"
"$bin" volume create -store "$store" -size 1M >"$dir/create.json"
vol=$(python -c 'import json,sys;print(json.load(open(sys.argv[1]))["volume"])' "$dir/create.json")
python - <<'PY' >"$dir/batch"
import sys
out=sys.stdout.buffer
out.write(b"ZS3VOLBATCH1\nwrite 0 8192\n")
out.write(bytes(range(256))*32)
out.write(b"zero 4096 4096\nresize 2097152\nwrite 1048576 4096\n")
out.write(bytes(range(255,-1,-1))*16)
out.write(b"commit\n")
PY
"$bin" volume apply -store "$store" -expect 1 "$vol" <"$dir/batch" >"$dir/apply.json"
python - "$dir/apply.json" <<'PY'
import json,sys
d=json.load(open(sys.argv[1]))
assert d["generation"]==2 and d["size"]==2097152,d
PY
"$bin" volume read -store "$store" -offset 0 -length 2097152 "$vol" >"$dir/output"
python - "$dir/output" <<'PY'
import hashlib,sys
expected=bytearray(2097152);expected[:4096]=bytes(range(256))*16;expected[1048576:1052672]=bytes(range(255,-1,-1))*16
got=open(sys.argv[1],"rb").read()
assert got==expected
print("CLI apply digest",hashlib.sha256(got).hexdigest())
PY
printf 'ZS3VOLBATCH1\nzero 0 4096\n' >"$dir/incomplete"
if "$bin" volume apply -store "$store" -expect 2 "$vol" <"$dir/incomplete";then echo "ERROR: incomplete batch accepted";exit 1;fi
"$bin" volume show -store "$store" "$vol" >"$dir/final.json"
python - "$dir/final.json" <<'PY'
import json,sys
d=json.load(open(sys.argv[1]));assert d["generation"]==2,d
PY
echo 'CLI one generation, incomplete input refused without publication'
