"""Consumers of one checkpoint generation on a server, independent or grouped.
usage: lab.py ENDPOINT TREE GEN CONSUMERS MODE [check=STATE.pt] [slow=I:MBPS] [cancel=I:MB] [prio=I,J]
CONSUMERS: tp:N | dp:MxN | pp:N | one     MODE: indep | group | mux
Prints one JSON line: per consumer first/last byte (s), bytes, sha256; server CPU s, rchar MB, peak RSS MB."""
import hashlib, json, os, re, sys, threading, time, urllib3
from botocore.auth import S3SigV4Auth
from botocore.awsrequest import AWSRequest
from botocore.credentials import Credentials
KEY, SECRET = "AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01"
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from topo import axis as _axis

http = urllib3.PoolManager(maxsize=64)
def call(ep, method, path, body=b"", stream=False, headers={}):
    r = AWSRequest(method, ep + path, data=body, headers=dict(headers)); S3SigV4Auth(Credentials(KEY, SECRET), "s3", "us-east-1").add_auth(r)
    a = http.request(method, ep + path, body=body, headers=dict(r.headers), preload_content=not stream, timeout=urllib3.Timeout(connect=10, read=600))
    if a.status >= 300: raise IOError(f"{path}: {a.status} {a.data[:300]}")
    return a

def shard(shape, ax, n, r):  # torch.chunk's boxes
    if ax is None or ax >= len(shape): return [0] * len(shape), list(shape)
    c = -(-shape[ax] // n); lo, hi = min(r * c, shape[ax]), min((r + 1) * c, shape[ax])
    f, t = [0] * len(shape), list(shape); f[ax], t[ax] = lo, hi; return f, t

def layer(name):
    m = re.search(r"layers\.(\d+)\.", name); return int(m[1]) if m else None

def consumers(tensors, spec):
    kind, _, g = spec.partition(":"); out = []
    ts = [t for t in tensors if t.get("shape")]
    if kind == "one": return [[{"name": t["name"], "dir": t.get("dir", ""), "format": t["format"]} for t in ts]]
    if kind in ("tp", "dp"):
        m, _, n = g.rpartition("x"); m, n = int(m or 1), int(n)
        for _ in range(m):
            for r in range(n):
                b = []
                for t in ts:
                    fr, to = shard(t["shape"], _axis(t["name"], _Shape(t["shape"])), n, r)
                    b.append({"name": t["name"], "dir": t.get("dir", ""), "format": t["format"], "from": fr, "to": to})
                out.append(b)
        return out
    if kind == "pp":
        n = int(g); L = max(layer(t["name"]) or 0 for t in ts) + 1; per = -(-L // n)
        for r in range(n):
            def mine(name):
                l = layer(name)
                if l is not None: return l // per == r
                return (r == 0) if "embed" in name else (r == n - 1)
            out.append([{"name": t["name"], "dir": t.get("dir", ""), "format": t["format"]} for t in ts if mine(t["name"])])
        return out
    sys.exit("consumers " + spec)

class _Shape:  # what topo.axis needs of a tensor
    def __init__(s, shape): s.shape = shape
    def dim(s): return len(s.shape)
    def size(s, i): return s.shape[i]

def server_pid(ep):
    port = ep.rsplit(":", 1)[1]; return open(f"/home/user/df216/pid.{port}").read().strip()

def proc(pid):
    st = open(f"/proc/{pid}/stat").read().rsplit(")", 1)[1].split(); cpu = (int(st[11]) + int(st[12])) / os.sysconf("SC_CLK_TCK")
    io = dict(l.split(": ") for l in open(f"/proc/{pid}/io").read().split("\n") if l)
    hwm = next(int(l.split()[1]) for l in open(f"/proc/{pid}/status") if l.startswith("VmHWM")) / 1024
    rss = next(int(l.split()[1]) for l in open(f"/proc/{pid}/status") if l.startswith("VmRSS")) / 1024
    return cpu, int(io["rchar"]), hwm, rss

def drain(resp, res, t0, slow=None, cancel=None, again=None):
    h, n, first = hashlib.sha256(), 0, None
    while True:
        for b in resp.stream(1 << 20):
            if first is None: first = time.time() - t0
            if cancel and n + len(b) >= cancel * 1e6: b = b[:int(cancel * 1e6) - n]
            h.update(b); n += len(b)
            if res.get("keep") is not None: res["keep"].append(b)
            if slow: time.sleep(len(b) / (slow * 1e6))
            if cancel and n >= cancel * 1e6: resp.close(); res.update(cancelled=n); break
        if not (cancel and again): break
        resp, cancel = again(n), None  # go on with a range
    res.update(first=round(first or 0, 4), last=round(time.time() - t0, 4), bytes=n, sha256=h.hexdigest()[:16])

def main():
    ep, tree, gen, spec, mode = sys.argv[1:6]; opts = dict(a.split("=", 1) for a in sys.argv[6:])
    q = f"tree={tree}&generation={gen}"
    tensors = json.loads(call(ep, "GET", f"/_zeros3/v1/checkpoint?{q}&tensors=1").data)["tensors"]
    cs = consumers(tensors, spec)
    slow = {int(a): float(b) for a, b in [opts["slow"].split(":")]} if "slow" in opts else {}
    cancel = {int(a): float(b) for a, b in [opts["cancel"].split(":")]} if "cancel" in opts else {}
    prio = [int(x) for x in opts.get("prio", "").split(",") if x]
    want = [[dict(b, **{"as": f"{i}"}) for i, b in enumerate(c)] for c in cs]
    res = [{"keep": [] if "check" in opts else None} for _ in cs]
    pid = server_pid(ep); c0, r0, _, rss0 = proc(pid); t0 = time.time()
    if mode == "indep":
        def one(i):
            drain(call(ep, "POST", f"/_zeros3/v1/checkpoint?{q}", json.dumps({"tensors": want[i]}).encode(), stream=True), res[i], t0, slow.get(i), cancel.get(i))
        th = [threading.Thread(target=one, args=(i,)) for i in range(len(cs))]
    elif mode == "group":
        body = {"buffer_mib": int(opts.get("buffer", 128)), "consumers": [{"name": f"c{i}", "tensors": w, "priority": (0 if i in prio else 1) if prio else 0} for i, w in enumerate(want)]}
        g = json.loads(call(ep, "POST", f"/_zeros3/v1/checkpoint?{q}&group=1", json.dumps(body).encode()).data)
        get = lambda i, at=0: call(ep, "GET", f"/_zeros3/v1/checkpoint?group={g['group']}&consumer=c{i}", stream=True, headers={"Range": f"bytes={at}-"} if at else {})
        def one(i):
            drain(get(i), res[i], t0, slow.get(i), cancel.get(i), (lambda at: get(i, at)) if "resume" in opts else None)
        th = [threading.Thread(target=one, args=(i,)) for i in range(len(cs))]
    else: sys.exit("mode " + mode)
    for t in th: t.start()
    for t in th: t.join()
    wall = time.time() - t0; c1, r1, hwm, _ = proc(pid)
    gd = {}
    if mode == "group":
        d = json.loads(call(ep, "GET", f"/_zeros3/v1/checkpoint?group={g['group']}").data)
        gd = {k: d[k] for k in ("units", "demand_bytes", "planned_bytes", "read_bytes", "reread_bytes", "dropped_units", "peak_held_bytes")}
        gd["states"] = "".join(c["state"][0] for c in d["consumers"])
    if "check" in opts: check(opts["check"], want, res)
    for r in res: r.pop("keep", None)
    print(json.dumps({"consumers": spec, "mode": mode, "wall": round(wall, 3), "server_cpu": round(c1 - c0, 2), "rchar_MB": round((r1 - r0) / 1e6, 1),
        "rss_hwm_MB": round(hwm), "rss_before_MB": round(rss0), "bytes_MB": round(sum(r["bytes"] for r in res) / 1e6, 1),
        "first_max": max(r["first"] for r in res), "last_max": max(r["last"] for r in res), "group": gd, "per": res, **{k: v for k, v in opts.items() if k != "check"}}))

def check(state, want, res):
    """The trusted independent reader: PyTorch slices the original state; every consumer's file must hold exactly that."""
    import torch
    from safetensors.torch import load
    d = torch.load(state, weights_only=True); full = {**d["model"], **d["optim"]}; bad = 0
    for w, r in zip(want, res):
        if r.get("cancelled") and r["bytes"] == r["cancelled"]: continue
        got = load(b"".join(r["keep"]))
        for b in w:
            t = full[b["name"]]
            if "from" in b: t = t[tuple(slice(f, e) for f, e in zip(b["from"], b["to"]))]
            x = got[b["as"]]
            bad += not (x.shape == t.shape and torch.equal(x.contiguous().view(-1).view(torch.uint8) if x.dim() else x.reshape(1).view(torch.uint8),
                                                          t.contiguous().view(-1).view(torch.uint8) if t.dim() else t.reshape(1).view(torch.uint8)))
    print(json.dumps({"check": "wrong" if bad else "equal", "wrong": bad, "consumers": len(want)}), file=sys.stderr)
    if bad: sys.exit(1)

main()
