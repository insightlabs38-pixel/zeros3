"""consume.py MODE JSON: one consumer of one epoch, in its own process. Prints what it took: time to the first sample, to the last,
samples, bytes, the SHA-256 of the IDs in the order read, and its peak memory. Modes:
  objects     boto3 lists the shards, GETs each whole, groups members by key; shards shuffled and a buffer as WebDataset does, by seed
  wds-tree    webdataset over the corpus tree's S3 names (s3://tree-ID/data/...), shardshuffle and a shuffle buffer, by seed
  wds-corpus  webdataset over the corpus stream of a plan: the order is the server's
  index       the corpus index of a plan, then a ranged GET of the tree's S3 name for every part"""
import hashlib, json, os, random, sys, time
sys.path.insert(0, os.path.dirname(__file__))
from lab import *
os.environ["no_proxy"] = os.environ["NO_PROXY"] = "127.0.0.1,localhost"
mode, a = sys.argv[1], json.loads(sys.argv[2])
url = a["url"]
s3 = boto3.client("s3", endpoint_url=url, aws_access_key_id=AK, aws_secret_access_key=SK, region_name="us-east-1", config=Config(s3={"addressing_style": "path"}))
def signed(path):
    r = botocore.awsrequest.AWSRequest(method="GET", url=url + path)
    botocore.auth.S3SigV4QueryAuth(CREDS, "s3", "us-east-1", expires=7200).add_auth(r)
    return r.url
t0 = time.perf_counter(); first = None; n = 0; nbytes = 0; h = hashlib.sha256(); limit = a.get("count") or 1 << 62
def took(parts):
    global first, n, nbytes
    if first is None: first = time.perf_counter() - t0
    n += 1; nbytes += sum(len(v) for v in parts.values()); h.update(sample_id(parts).encode() + b"\n")
    return n >= limit
def buffered(it, size, rng):
    buf = []
    for x in it:
        if len(buf) < size: buf.append(x); continue
        k = rng.randrange(len(buf)); yield buf[k]; buf[k] = x
    rng.shuffle(buf); yield from buf
rng = random.Random(a.get("seed", 0))
if mode == "objects":
    keys = [o["Key"] for pg in s3.get_paginator("list_objects_v2").paginate(Bucket=a["bucket"], Prefix=a["prefix"]) for o in pg.get("Contents", []) if o["Key"].endswith(".tar")]
    rng.shuffle(keys)
    def all_samples():
        for k in keys: yield from read_tar_samples(s3.get_object(Bucket=a["bucket"], Key=k)["Body"])
    for key, parts in buffered(all_samples(), a.get("buffer", 1000), rng):
        if took(parts): break
elif mode in ("wds-tree", "wds-corpus"):
    import webdataset as wds
    if mode == "wds-tree":
        urls = [signed(f"/tree-{a['tree']}/{p}") for p in a["paths"]]
        ds = wds.WebDataset(urls, shardshuffle=len(urls), seed=a.get("seed", 0)).shuffle(a.get("buffer", 1000), rng=rng)
    else:
        ds = wds.WebDataset([signed("/_zeros3/v1/corpus?" + a["query"])], shardshuffle=False)
    for s in ds:
        if took({k: v for k, v in s.items() if not k.startswith("__")}): break
elif mode == "index":
    import urllib.request
    lines = urllib.request.urlopen(signed("/_zeros3/v1/corpus?" + a["query"] + "&format=index")).read().split(b"\n")
    for l in lines[1:]:
        if not l: continue
        x = json.loads(l); parts = {}
        for p in x["parts"]:
            parts[p["name"]] = s3.get_object(Bucket="tree-" + a["tree"], Key=p["path"], Range=f"bytes={p['offset']}-{p['offset'] + p['length'] - 1}")["Body"].read()
        if took(parts): break
print(json.dumps({"mode": mode, "first_s": round(first or 0, 3), "total_s": round(time.perf_counter() - t0, 2), "samples": n, "mb": round(nbytes / 1e6, 1),
                  "ids": h.hexdigest()[:16], "peak_mb": peak_mb(), **{k: a[k] for k in ("label",) if k in a}}), flush=True)
