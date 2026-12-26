#!/usr/bin/env bash
# Every command of `zeros3 iceberg`, on a running server and on a stopped store, with the fixtures. cli.sh ZEROS3 REPO
set -euo pipefail
Z=$1 F=$2/testdata/df215 W=$(mktemp -d) P=9331
export AWS_ACCESS_KEY_ID=labkey AWS_SECRET_ACCESS_KEY=labsecretkey0123 NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
U=http://127.0.0.1:$P
"$Z" serve -store "$W/s" -addr 127.0.0.1:$P >"$W/log" 2>&1 & S=$!
trap 'kill $S 2>/dev/null || true; rm -rf "$W"' EXIT
for _ in $(seq 100); do curl -s -o /dev/null $U && break; sleep 0.05; done
for b in lake eu; do curl -sf -o /dev/null --aws-sigv4 aws:amz:us-east-1:s3 --user labkey:labsecretkey0123 -X PUT $U/$b; done
say() { echo "== $*"; }
get() { python3 -c "import json,sys; x=json.load(sys.stdin); print(eval(sys.argv[1]))" "$1"; }
say "inspect";            "$Z" iceberg inspect "$F/green2.tar" | get '(x["base"][:8], len(x["files"]), sorted(x["refs"]))'
say "an increment first"; "$Z" iceberg import -endpoint $U "$F/green2.tar" 2>&1 >/dev/null | cut -c1-120 && true
say "import, same place"; "$Z" iceberg import -endpoint $U "$F/green1.tar" "$F/green2.tar" | get '[(r["files"], r["files_rewritten"]) for r in x]'
say "import, elsewhere";  "$Z" iceberg import -endpoint $U -to s3://eu/t "$F/green1.tar" "$F/green2.tar" | get '[(r["files"], r["files_rewritten"]) for r in x]'
M=$("$Z" iceberg inspect "$F/green2.tar" | get 'x["metadata_location"]')
say "show";               "$Z" iceberg show -endpoint $U $M | get '[(s["operation"], s["data_files"], s["records"]) for s in x["snapshots"]]'
say "files";              "$Z" iceberg files -endpoint $U s3://eu/t | get 'len(x), all(f["path"].startswith("s3://eu/t/") for f in x)'
say "verify";             "$Z" iceberg verify -endpoint $U -deep s3://eu/t | get 'x["files"], x["records"], x["problems"]'
say "clone";              "$Z" iceberg clone -endpoint $U -ref nov $M s3://eu/nov | get 'x["snapshots"], x["files_by_reference"], x["files_rewritten"]'
say "export on an index"; "$Z" iceberg inspect "$F/green1.tar" >"$W/1.json"; "$Z" iceberg export -endpoint $U -base "$W/1.json" -out "$W/2.tar" $M | get 'x["files"], x["files_in_export"]'
say "clean";              "$Z" iceberg clean -endpoint $U -older-than 0s $M | get 'x["files"], len(x["unnamed"])'
kill $S; wait $S || true
say "stopped store";      "$Z" iceberg verify -store "$W/s" s3://eu/nov | get 'x["files"], x["problems"]'
"$Z" iceberg export -store "$W/s" -compression lzma -out "$W/3.tar" s3://eu/t | get 'x["files_in_export"]'
"$Z" iceberg import -store "$W/s" -to s3://eu/again "$W/3.tar" | get '[(r["files"], r["files_by_reference"]) for r in x]'
say "as an archive";      "$Z" archive verify "$W/3.tar" >/dev/null; "$Z" archive protect "$W/3.tar" >/dev/null; "$Z" archive extract -out "$W/x" "$W/3.tar" >/dev/null; find "$W/x" -type f | wc -l
say "without zeros3: the reader inside the file"
mkdir "$W/py"; tar -xOf "$W/3.tar" --wildcards '*/zs3archive.py' >"$W/py/zs3archive.py"
(cd "$W/py" && python3 zs3archive.py extract -o "$W/y" "$W/3.tar" >/dev/null)
python3 - "$W" <<'P'
import glob, hashlib, json, os, sys
top = next(r for r, d, f in os.walk(sys.argv[1] + "/y") if "table.json" in f)
x = json.load(open(top + "/table.json"))
n = 0
for f in x["files"]:
    rest = f["path"][len(x["table"]) + 1:]
    p = [q for q in (top + "/data/" + rest, top + "/meta/" + rest) if os.path.exists(q)][0]
    assert hashlib.sha256(open(p, "rb").read()).hexdigest() == f["sha256"], p
    n += 1
print(n, "files, each with the digest of the index")
P
