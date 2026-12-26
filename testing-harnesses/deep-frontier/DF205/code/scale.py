#!/usr/bin/env python3
"""scale.py WORK NEW OBJECTS: opening a view of a large prefix of which little changed against a capture; reads through a view against the bucket."""
import json, os, shutil, sys, threading, time, uuid
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import lab

med = lambda l: sorted(l)[len(l) // 2]
w, z, n = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2]), int(sys.argv[3])
os.makedirs(w, exist_ok=True)
store = os.path.join(w, "scale")
shutil.rmtree(store, ignore_errors=True)
srv = lab.Server(z, store, 9208)
lab.Client(9208).do("PUT", "/big")

def put(g, k):
    c = lab.Client(9208)
    for i in range(g, n, k):
        c.do("PUT", "/big/p/%02d/%07d" % (i % 50, i), body=b"object %d" % i)

ts = [threading.Thread(target=put, args=(g, 8)) for g in range(8)]
[t.start() for t in ts]
[t.join() for t in ts]
c = lab.Client(9208)
m = [{"name": "docs", "kind": "snapshot", "bucket": "big", "prefix": "p"}]
series, rows = str(uuid.uuid4()), {"first view": [], "view": [], "view, nothing changed": [], "capture": []}
def timed(what, fn):
    t = time.perf_counter()
    r = fn()
    rows[what].append(1000 * (time.perf_counter() - t))
    return r
def change(r):
    for i in range(20):
        c.do("PUT", "/big/p/%02d/%07d" % (i % 50, i * 997 % n), body=b"round %d" % r)
first = timed("first view", lambda: c.view(m))
for r in range(7):
    change(r)
    v = timed("view", lambda: c.view(m))
    x = timed("view, nothing changed", lambda: c.view(m))
    assert x["cut"] == v["cut"] != first["cut"]
    c.do("DELETE", "/_zeros3/v1/view", {"view": x["view"]})
    c.do("DELETE", "/_zeros3/v1/view", {"view": v["view"]})
    change(r + 100)
    q = {"version": 1, "series": series, "operation": str(uuid.uuid4())}
    if not r:
        q.update(new=True, name="scale", members=m)
    timed("capture", lambda: c.do("POST", "/_zeros3/v1/capture", body=json.dumps(q).encode()))
v = c.view(m)
reads = {}
for r in range(9):
    for what, at in (("bucket", "/big/p"), ("view", "/%s/docs" % v["bucket"]), ("bucket again", "/big/p")):
        t = time.perf_counter()
        for i in range(400):
            k = (i * 7919 + r) % n
            c.do("GET", at + "/%02d/%07d" % (k % 50, k))
        reads.setdefault("get, " + what, []).append(1000 * (time.perf_counter() - t) / 400)
        t = time.perf_counter()
        for i in range(10):
            c.do("GET", "/" + at.split("/")[1], {"list-type": 2, "prefix": at.split("/")[2] + "/", "start-after": at.split("/")[2] + "/%02d" % (5 * i), "max-keys": 1000})
        reads.setdefault("list of 1000, " + what, []).append(1000 * (time.perf_counter() - t) / 10)
print(json.dumps({"objects": n, "ms": {k: round(med(l), 3) for k, l in {**rows, **reads}.items()}}))
srv.stop()
