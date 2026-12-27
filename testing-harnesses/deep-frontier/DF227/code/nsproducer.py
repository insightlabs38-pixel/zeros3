#!/usr/bin/env python3
"""nsproducer.py HOST GITDIR BUCKET FROM TO: a producer of namespace changes. FROM '' puts every file of TO with one PUT each
(the first generation); otherwise each first-parent commit FROM..TO is one transaction (section 16zq) of puts and deletes,
oldest first. Keys are paths. Prints one JSON line: commits, transactions, PUTs, keys changed, bytes sent, seconds."""
import base64, json, subprocess, sys, time
sys.path.insert(0, __import__("os").path.dirname(__file__))
from s3sig import S3

host, git, bucket, lo, hi = sys.argv[1:6]
s3 = S3(host)
cat = subprocess.Popen(["git", "-C", git, "cat-file", "--batch"], stdin=subprocess.PIPE, stdout=subprocess.PIPE)
def blob(rev, path):
    cat.stdin.write(f"{rev}:{path}\n".encode()); cat.stdin.flush()
    head = cat.stdout.readline().split()
    if len(head) < 3 or head[1] != b"blob":
        return None
    data = cat.stdout.read(int(head[2])); cat.stdout.read(1)
    return data
def uuid7():
    import os
    b = bytearray(int(time.time() * 1000).to_bytes(6, "big") + os.urandom(10))
    b[6] = 0x70 | b[6] & 0x0F; b[8] = 0x80 | b[8] & 0x3F
    h = b.hex()
    return f"{h[:8]}-{h[8:12]}-{h[12:16]}-{h[16:20]}-{h[20:]}"
t0, n = time.time(), {"commits": 0, "transactions": 0, "puts": 0, "keys": 0, "bytes": 0}
if not lo:
    paths = subprocess.run(["git", "-C", git, "-c", "core.quotepath=off", "ls-tree", "-r", "-z", "--name-only", hi], check=True, capture_output=True).stdout.decode().split("\0")
    for p in filter(None, paths):
        b = blob(hi, p)
        st, _, body = s3.req("PUT", f"/{bucket}/{p}", body=b, headers={"x-amz-meta-commit": hi})
        assert st == 200, (p, st, body[:200])
        n["puts"] += 1; n["keys"] += 1; n["bytes"] += len(b)
else:
    log = subprocess.run(["git", "-C", git, "-c", "core.quotepath=off", "log", "--first-parent", "--reverse", "-m", "--no-renames", "--name-status", "--format=@%H", f"{lo}..{hi}"],
                         check=True, capture_output=True, text=True).stdout
    commits, c = [], None
    for line in log.splitlines():
        if line.startswith("@"):
            c = [line[1:], []]; commits.append(c)
        elif line.strip():
            st, p = line.split("\t", 1); c[1].append((st[0], p))
    for sha, changes in commits:
        n["commits"] += 1
        do, size = [], 0
        for st, p in changes:
            if st == "D":
                do.append({"delete": f"s3://{bucket}/{p}"})
            else:
                b = blob(sha, p)
                size += len(b); n["bytes"] += len(b)
                do.append({"put": f"s3://{bucket}/{p}", "base64": base64.b64encode(b).decode(), "metadata": {"commit": sha}})
        if not do:
            continue
        req = json.dumps({"transaction_version": 1, "do": do}).encode()
        st, _, body = s3.req("POST", "/_zeros3/v1/transaction", body=req, headers={"content-type": "application/json", "x-zeros3-operation-id": uuid7()})
        assert st == 200, (sha, st, body[:300])
        n["transactions"] += 1; n["keys"] += len(do)
n["s"], n["requests"], n["sent_mb"] = round(time.time() - t0, 2), s3.requests, round(s3.up / 1e6, 2)
print(json.dumps(n))
