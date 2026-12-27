#!/usr/bin/env python3
"""s3.py METHOD HOST:PORT PATH[?QUERY] [BODYFILE]: one SigV4-signed request; prints the body (credentials from AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY)."""
import datetime, hashlib, hmac, http.client, os, sys, urllib.parse
method, host, target = sys.argv[1:4]
body = open(sys.argv[4], "rb").read() if len(sys.argv) > 4 else b""
path, _, query = target.partition("?")
ak, sk, rg = os.environ["AWS_ACCESS_KEY_ID"], os.environ["AWS_SECRET_ACCESS_KEY"], "us-east-1"
d = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
h = {"host": host, "x-amz-date": d, "x-amz-content-sha256": hashlib.sha256(body).hexdigest()}
if body and "?" in target and ("lifecycle" in query or "versioning" in query):
    import base64
    h["content-md5"] = base64.b64encode(hashlib.md5(body).digest()).decode()
q = "&".join(sorted(f"{urllib.parse.quote(k, safe='-_.~')}={urllib.parse.quote(v, safe='-_.~')}" for k, v in urllib.parse.parse_qsl(query, keep_blank_values=True)))
names = ";".join(sorted(h))
can = "\n".join([method, path, q, "".join(f"{k}:{h[k]}\n" for k in sorted(h)), names, h["x-amz-content-sha256"]])
sc = f"{d[:8]}/{rg}/s3/aws4_request"
sts = "\n".join(["AWS4-HMAC-SHA256", d, sc, hashlib.sha256(can.encode()).hexdigest()])
k = ("AWS4" + sk).encode()
for x in (d[:8], rg, "s3", "aws4_request"):
    k = hmac.new(k, x.encode(), hashlib.sha256).digest()
h["authorization"] = f"AWS4-HMAC-SHA256 Credential={ak}/{sc}, SignedHeaders={names}, Signature={hmac.new(k, sts.encode(), hashlib.sha256).hexdigest()}"
c = http.client.HTTPConnection(host)
c.request(method, path + ("?" + q if q else ""), body, h)
r = c.getresponse()
out = r.read()
sys.stdout.buffer.write(out)
sys.exit(0 if r.status < 300 else f"{method} {target}: {r.status} {out[:300]!r}")
