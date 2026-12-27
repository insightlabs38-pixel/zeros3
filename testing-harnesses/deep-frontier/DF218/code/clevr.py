"""clevr.py ZEROS3 WORK CLEVR_DIR C4_JSONL: the corpus lab on real shards (CLEVR as WebDataset, CC BY 4.0) and real text (C4, ODC-BY).
One host, loopback; every consumer runs in a process of its own; rounds interleave. Prints JSON lines."""
import hashlib, json, os, random, shutil, subprocess, sys, tarfile, io, time, uuid
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from lab import *
Z, W, CL, C4 = sys.argv[1:5]
shutil.rmtree(W, ignore_errors=True); os.makedirs(W)
here = os.path.dirname(os.path.abspath(__file__))
S = Server(Z, W + "/s", 19410)
out = lambda **x: print(json.dumps(x), flush=True)
S.s3.create_bucket(Bucket="lake")
shards = sorted(f"train/{f}" for f in os.listdir(CL + "/train")) + sorted(f"val/{f}" for f in os.listdir(CL + "/val"))
for f in shards: S.s3.upload_file(f"{CL}/{f}", "lake", f"clevr/{f}")
S.s3.upload_file(C4, "lake", "text/c4/validation-0.jsonl")
def step(what, *a, **extra):
    c, w, d, t = S.cpu(), S.written(), S.disk(), time.perf_counter(); o = S.cmd(*a)
    x = dict(what=what, s=round(time.perf_counter() - t, 3), cpu_s=round(S.cpu() - c, 2), written_mb=round((S.written() - w) / 1e6, 2), disk_mb=round((S.disk() - d) / 1e6, 2), **extra)
    try: x["out"] = {k: v for k, v in json.loads(o).items() if k in ("samples", "items", "pages", "index_bytes", "items_indexed", "bytes_indexed", "pages_read", "pages_written", "pages_kept", "samples_added", "samples_removed", "compared", "root", "generation", "ok")}
    except Exception: pass
    out(**x); return o
ser = json.loads(step("capture", "capture", "create", "-name", "clevr", "data=s3://lake/clevr"))["series"]
tree = str(uuid.uuid4())
step("build", "corpus", "build", "-create", "-split", "dir", tree, f"capture:{ser}@1")
paths = sorted({p for p in [f"data/{f}" for f in shards] if p.startswith("data/train/")})
def consume(mode, **a):
    a["url"] = S.url; c = S.cpu()
    r = subprocess.run([sys.executable, here + "/consume.py", mode, json.dumps(a)], capture_output=True, text=True)
    if r.returncode: raise RuntimeError(r.stderr[-2000:])
    x = json.loads(r.stdout.strip().split("\n")[-1]); x["server_cpu_s"] = round(S.cpu() - c, 2); x["server_rss_mb"] = S.rss(); out(what="epoch", **x); return x
plans = {"none": "", "window": "&shuffle=window&seed=s&epoch=1", "global": "&shuffle=global&seed=s&epoch=1"}
for rnd in range(3):
    consume("objects", bucket="lake", prefix="clevr/train/", seed=rnd, label=f"objects r{rnd}")
    consume("wds-tree", tree=tree, paths=paths, seed=rnd, label=f"wds-tree r{rnd}")
    for k, q in plans.items(): consume("wds-corpus", query=f"tree={tree}&split=train{q}", label=f"corpus {k} r{rnd}")
    consume("objects", bucket="lake", prefix="clevr/train/", seed=rnd, label=f"objects again r{rnd}")
consume("index", tree=tree, query=f"tree={tree}&split=train&shuffle=global&seed=s", count=2000, label="index + ranged GETs, global, 2000")
# The same plan twice, and the order that verify.py computes; the ranks of a world together.
a = consume("wds-corpus", query=f"tree={tree}&split=train&shuffle=window&seed=s&epoch=2", label="determinism 1")
b = consume("wds-corpus", query=f"tree={tree}&split=train&shuffle=window&seed=s&epoch=2", label="determinism 2")
x = consume("wds-tree", tree=tree, paths=paths, seed=7, label="wds determinism 1"); y = consume("wds-tree", tree=tree, paths=paths, seed=7, label="wds determinism 2")
out(what="same plan, same order", corpus=a["ids"] == b["ids"], wds_seeded=x["ids"] == y["ids"])
t = time.perf_counter()
procs = [subprocess.Popen([sys.executable, here + "/consume.py", "wds-corpus", json.dumps({"url": S.url, "query": f"tree={tree}&split=train&shuffle=window&seed=s&rank={r}&world=4", "label": f"rank {r}"})], stdout=subprocess.PIPE, text=True) for r in range(4)]
ranks = [json.loads(p.communicate()[0].strip().split("\n")[-1]) for p in procs]
ids = set(); n = 0
for r in range(4):
    l = [json.loads(z)["id"] for z in S.cmd("corpus", "read", "-split", "train", "-shuffle", "window", "-seed", "s", "-rank", str(r), "-world", "4", "-format", "index", tree).decode().strip().split("\n")[1:]]
    n += len(l); ids |= set(l)
out(what="4 ranks at once", s=round(time.perf_counter() - t, 2), samples=sum(x["samples"] for x in ranks), distinct=len(ids), listed=n, per_rank=[x["samples"] for x in ranks])
# Random access: a sample by its place in a plan, and by ID.
lat = []
for i in range(60):
    p = random.Random(i).randrange(40000); t = time.perf_counter()
    S.cmd("corpus", "sample", "-split", "train", "-shuffle", "global", "-seed", "s", "-position", str(p), "-data", tree); lat.append(time.perf_counter() - t)
lat.sort(); out(what="one sample by position (global), command", p50_ms=round(1000 * lat[30], 1), p95_ms=round(1000 * lat[57], 1))
import urllib.request
idx = urllib.request.urlopen(S.sign(f"/_zeros3/v1/corpus?tree={tree}&split=train&format=index")).read().split(b"\n")[1:-1]
lat = []
for i in range(200):
    x = json.loads(idx[random.Random(i).randrange(len(idx))]); t = time.perf_counter()
    for p in x["parts"]: S.s3.get_object(Bucket="tree-" + tree, Key=p["path"], Range=f"bytes={p['offset']}-{p['offset'] + p['length'] - 1}")["Body"].read()
    lat.append(time.perf_counter() - t)
lat.sort(); out(what="one sample by ranged GETs of its parts, index held", p50_ms=round(1000 * lat[100], 2), p95_ms=round(1000 * lat[190], 2))
lat = []
for i in range(5):
    t = time.perf_counter(); S.s3.get_object(Bucket="lake", Key=f"clevr/train/{os.listdir(CL + '/train')[i % 4]}")["Body"].read(); lat.append(time.perf_counter() - t)
out(what="one sample without an index: the whole shard", p50_ms=round(1000 * sorted(lat)[2], 1))
# A new version: 100 samples out of one shard, another shard in another order, the validation shard moved into train.
def rewrite(src, keep, rng):
    t = tarfile.open(src); ms = t.getmembers(); groups = {}
    for m in ms: groups.setdefault(m.name.split(".")[0], []).append(m)
    ks = [k for k in groups if keep(k)]; rng.shuffle(ks) if rng else None
    b = io.BytesIO(); w = tarfile.open(fileobj=b, mode="w", format=tarfile.USTAR_FORMAT)
    for k in ks:
        for m in groups[k]: w.addfile(m, t.extractfile(m))
    w.close(); return b.getvalue()
tr = sorted(os.listdir(CL + "/train"))
S.s3.put_object(Bucket="lake", Key=f"clevr/train/{tr[2]}", Body=rewrite(f"{CL}/train/{tr[2]}", lambda k: hash(k) % 100 != 0, None))
S.s3.put_object(Bucket="lake", Key=f"clevr/train/{tr[1]}", Body=rewrite(f"{CL}/train/{tr[1]}", lambda k: True, random.Random(1)))
v = sorted(os.listdir(CL + "/val"))[0]
S.s3.copy_object(Bucket="lake", Key=f"clevr/train/moved-{v}", CopySource={"Bucket": "lake", "Key": f"clevr/val/{v}"}); S.s3.delete_object(Bucket="lake", Key=f"clevr/val/{v}")
step("capture 2", "capture", "take", ser)
step("build 2, from the base", "corpus", "build", "-split", "dir", tree, f"capture:{ser}@2")
fresh = str(uuid.uuid4())
step("build 2, fresh", "corpus", "build", "-create", "-split", "dir", fresh, f"capture:{ser}@2")
d = json.loads(S.cmd("corpus", "diff", f"{tree}@1", "2"))
out(what="diff 1 to 2", added=d["added"], removed=d["removed"], same=d["same"], pages_read=d["pages_read"])
step("verify 2", "corpus", "verify", tree)
# Text: a line a sample.
S.s3.put_object(Bucket="lake", Key="text/c4/notes.txt", Body=b"x")
ts = json.loads(step("capture text", "capture", "create", "-name", "text", "data=s3://lake/text"))["series"]
text = str(uuid.uuid4())
step("build text", "corpus", "build", "-create", "-split", "train=99,val=1:t", text, f"capture:{ts}@1")
for rnd in range(2):
    for k, q in plans.items(): consume("wds-corpus", query=f"tree={text}&split=train{q}", label=f"text {k} r{rnd}")
# Elsewhere, without the original: a bundle of the tree into another store, verified there; files out of it verified without zeros3.
step("bundle out", "tree", "bundle-export", "-out", W + "/c.bundle", tree)
S.stop()
T = Server(Z, W + "/t", 19411); S = T
step("bundle in", "tree", "bundle-import", W + "/c.bundle")
step("verify elsewhere", "corpus", "verify", tree)
S.cmd("tree", "export", "-out", W + "/files", tree)
t = time.perf_counter(); r = subprocess.run([sys.executable, here + "/verify.py", W + "/files"], capture_output=True, text=True)
out(what="verify.py, no zeros3", s=round(time.perf_counter() - t, 2), result=r.stdout.strip() or r.stderr[-500:])
plan = {"split": "train", "shuffle": "window", "seed": "s", "epoch": 3, "rank": 1, "world": 3}
mine = subprocess.run([sys.executable, here + "/verify.py", W + "/files", json.dumps(plan)], capture_output=True, text=True).stdout.split()
theirs = [json.loads(z)["id"] for z in S.cmd("corpus", "read", "-split", "train", "-shuffle", "window", "-seed", "s", "-epoch", "3", "-rank", "1", "-world", "3", "-format", "index", tree).decode().strip().split("\n")[1:]]
out(what="a plan's order by verify.py and by the server", same=mine == theirs, samples=len(theirs))
S.stop()
