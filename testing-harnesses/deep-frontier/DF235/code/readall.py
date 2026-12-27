#!/usr/bin/env python3
"""readall.py HOST:PORT BUCKET OUTDIR: list the bucket and GET every current object over one connection (SigV4), writing the
files below OUTDIR; prints the seconds of the GETs and their p50/p99 in ms."""
import datetime, hashlib, hmac, http.client, os, sys, time, re, urllib.parse
host, bucket, out = sys.argv[1:4]
ak, sk, rg = os.environ["AWS_ACCESS_KEY_ID"], os.environ["AWS_SECRET_ACCESS_KEY"], "us-east-1"
c = http.client.HTTPConnection(host)
def req(path, query=""):
    d = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    h = {"host": host, "x-amz-date": d, "x-amz-content-sha256": hashlib.sha256(b"").hexdigest()}
    q = "&".join(sorted(f"{urllib.parse.quote(k, safe='-_.~')}={urllib.parse.quote(v, safe='-_.~')}" for k, v in urllib.parse.parse_qsl(query, keep_blank_values=True)))
    names = ";".join(sorted(h))
    p = urllib.parse.quote(path, safe="/-_.~")
    can = "\n".join(["GET", p, q, "".join(f"{k}:{h[k]}\n" for k in sorted(h)), names, h["x-amz-content-sha256"]])
    sc = f"{d[:8]}/{rg}/s3/aws4_request"
    sts = "\n".join(["AWS4-HMAC-SHA256", d, sc, hashlib.sha256(can.encode()).hexdigest()])
    k = ("AWS4" + sk).encode()
    for x in (d[:8], rg, "s3", "aws4_request"):
        k = hmac.new(k, x.encode(), hashlib.sha256).digest()
    h["authorization"] = f"AWS4-HMAC-SHA256 Credential={ak}/{sc}, SignedHeaders={names}, Signature={hmac.new(k, sts.encode(), hashlib.sha256).hexdigest()}"
    c.request("GET", p + ("?" + q if q else ""), None, h)
    r = c.getresponse()
    b = r.read()
    if r.status != 200:
        sys.exit(f"GET {path}: {r.status}")
    return b
keys, token = [], ""
while True:
    b = req("/" + bucket, "list-type=2&max-keys=1000" + ("&continuation-token=" + token if token else "")).decode()
    keys += [urllib.parse.unquote(k) if False else k for k in re.findall("<Key>(.*?)</Key>", b)]
    m = re.search("<NextContinuationToken>(.*?)</NextContinuationToken>", b)
    if not m:
        break
    token = m.group(1)
lat, t = [], time.time()
for k in keys:
    k = k.replace("&amp;", "&").replace("&lt;", "<").replace("&gt;", ">").replace("&quot;", '"').replace("&apos;", "'")
    s = time.perf_counter(); b = req("/" + bucket + "/" + k); lat.append((time.perf_counter() - s) * 1000)
    os.makedirs(os.path.dirname(os.path.join(out, k)), exist_ok=True)
    open(os.path.join(out, k), "wb").write(b)
lat.sort()
print(f"{time.time()-t:.3f} s, {len(keys)} GETs, p50 {lat[len(lat)//2]:.2f} ms, p99 {lat[min(len(lat)-1, len(lat)*99//100)]:.2f} ms")
