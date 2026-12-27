#!/usr/bin/env python3
"""mb.py HOST:PORT BUCKET: create a bucket with a SigV4-signed PUT (credentials from AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY)."""
import datetime, hashlib, hmac, http.client, os, sys
host, bucket = sys.argv[1:3]
ak, sk, rg = os.environ["AWS_ACCESS_KEY_ID"], os.environ["AWS_SECRET_ACCESS_KEY"], "us-east-1"
d = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
h = {"host": host, "x-amz-date": d, "x-amz-content-sha256": hashlib.sha256(b"").hexdigest()}
names = ";".join(sorted(h))
can = "\n".join(["PUT", "/" + bucket, "", "".join(f"{k}:{h[k]}\n" for k in sorted(h)), names, h["x-amz-content-sha256"]])
sc = f"{d[:8]}/{rg}/s3/aws4_request"
sts = "\n".join(["AWS4-HMAC-SHA256", d, sc, hashlib.sha256(can.encode()).hexdigest()])
k = ("AWS4" + sk).encode()
for x in (d[:8], rg, "s3", "aws4_request"):
    k = hmac.new(k, x.encode(), hashlib.sha256).digest()
h["authorization"] = f"AWS4-HMAC-SHA256 Credential={ak}/{sc}, SignedHeaders={names}, Signature={hmac.new(k, sts.encode(), hashlib.sha256).hexdigest()}"
c = http.client.HTTPConnection(host)
c.request("PUT", "/" + bucket, b"", h)
r = c.getresponse()
r.read()
sys.exit(0 if r.status in (200, 409) else f"PUT /{bucket}: {r.status}")
