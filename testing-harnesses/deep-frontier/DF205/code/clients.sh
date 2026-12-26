#!/bin/bash
# clients.sh WORK NEW PIN VENV: a view through the command line, boto3 and the AWS CLI, and a store with an open view under the pin's build. WORK is one of lab.py's.
set -euo pipefail
w=$(realpath "$1") z=$(realpath "$2") pin=$(realpath "$3") v=$(realpath "$4")
export AWS_ACCESS_KEY_ID=testkey AWS_SECRET_ACCESS_KEY=testsecret0123456789 AWS_REGION=us-east-1 AWS_DEFAULT_REGION=us-east-1 NO_PROXY=127.0.0.1 no_proxy=127.0.0.1
read -r tree vol < <(python3 -c 'import json,sys; print(*json.load(open(sys.argv[1])))' "$w/state.json")
s=$w/clients; rm -rf "$s"; cp -a "$w/base" "$s"; e=http://127.0.0.1:9209
serve() { "$1" serve -store "$s" -addr 127.0.0.1:9209 -access-key testkey -secret-key testsecret0123456789 2>> "$w/clients.log" & p=$!; until curl -s -o /dev/null $e; do sleep 0.05; done; }
trap 'kill $p 2>/dev/null || true' EXIT
serve "$z"
cat > "$w/read.py" <<'P'
import boto3, hashlib, os, sys
c = boto3.client("s3"); b, src = os.environ["ZEROS3_VIEW_BUCKET"], sys.argv[1]
n = 0
for page in c.get_paginator("list_objects_v2").paginate(Bucket=b):
    for o in page.get("Contents", []):
        m, rel = o["Key"].split("/", 1) if "/" in o["Key"] else (o["Key"], "")
        got = c.get_object(Bucket=b, Key=o["Key"])["Body"] if rel else None
        if rel:
            assert got.read() == open(os.path.join(src, {"docs": "0-0", "conf": "1-0"}[m], rel), "rb").read(), o["Key"]
        else:
            r = c.get_object(Bucket=b, Key=o["Key"], Range="bytes=4096-69631")
            f = open(os.path.join(src, "disk0.img"), "rb"); f.seek(4096)
            assert r["Body"].read() == f.read(65536) and r["ContentLength"] == 65536
        n += 1
try:
    c.put_object(Bucket=b, Key="docs/x", Body=b""); sys.exit("written")
except c.exceptions.ClientError as x:
    print("boto3:", n, "files equal; a write is", x.response["Error"]["Code"])
sys.exit(7)
P
r=0; "$z" view run -endpoint $e docs=s3://shop/docs conf=tree:$tree disk=volume:$vol -- "$v/bin/python" "$w/read.py" "$w/src" || r=$?
echo "view run: exit status $r (7 is the program's); views left: $("$z" view list -endpoint $e | tr -d '\n')"
"$z" view open -endpoint $e docs=s3://shop/docs conf=tree:$tree disk=volume:$vol > "$w/v.json"; id=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["view"])' "$w/v.json")
"$v/bin/aws" --endpoint-url $e s3 sync --only-show-errors s3://view-$id/docs "$w/synced"; diff -r "$w/synced" "$w/src/0-0" && echo "aws s3 sync: equal"; rm -rf "$w/synced"
"$z" view cat -endpoint $e -offset 1000000 -length 9000000 $id disk.img | cmp - <(tail -c +1000001 "$w/src/disk0.img" | head -c 9000000) && echo "view cat: equal"
echo "view ls: $("$z" view ls -endpoint $e $id conf/ | wc -l) files, $(find "$w/src/1-0" -type f | wc -l) in the source"
kill -9 $p; wait $p 2>/dev/null || true
echo "after SIGKILL, stopped store: $("$z" view list -store "$s" | grep -c '"cut"') view"
"$pin" verify -store "$s" 2>&1 | tail -1 | cut -c1-200
serve "$pin"; "$v/bin/aws" --endpoint-url $e s3 ls s3://view-$id/ 2>&1 | tail -1 | cut -c1-160 || true; echo "the pin's build serves the store: $("$v/bin/aws" --endpoint-url $e s3 ls --recursive s3://shop/docs | wc -l) objects"
kill $p; wait $p 2>/dev/null || true
serve "$z"; "$z" view cat -endpoint $e -length 100 $id docs/go.mod | head -1; "$z" view end -endpoint $e $id; ls "$s" | grep -c views || echo "ended: no views/"
