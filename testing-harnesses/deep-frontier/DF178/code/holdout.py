"""Held-out restores. usage: holdout.py STATE MBIT ROUNDS CASE...   run in the lab directory with ./pin ./new ./relay ho/ (HOLDOUT.md)
Prints per case and arm: received MB, wall s, CPU s of the source server and of everything on the host, MB written on the host."""
import json, os, shutil, statistics as st, subprocess, sys, time, urllib.request, resource, filecmp, random
state, mbit, rounds, cases = sys.argv[1], sys.argv[2], int(sys.argv[3]), sys.argv[4:]
for k in [k for k in os.environ if k.startswith("AWS_")]: del os.environ[k]
LAY = {"qwen": ["hf1", "mp6", "dcp3", "dcp4x2", "hf4"], "conv": ["hf1", "mp6", "dcp3", "dcp4x2", "hf4"], "neox": ["neox/mp6", "neox2/mp6", "tuned/mp6"],
    "qwen8": ["hf1", "mp3", "dcp6", "dcp2x3"], "neox7": ["neox7/mp3", "neox72/mp3", "tuned7/mp3"]}[state]
SRC = [f"ho/l/{l}" if "/" in l else f"ho/l/{state}/{l}" for l in LAY]
S, W = f"ho/s/{state}", f"ho/w/{state}"
def out(*a): return json.loads(subprocess.run(a, check=True, capture_output=True, text=True).stdout)
if not os.path.exists(S + ".tree"):
    os.makedirs("ho/s", exist_ok=True); tree = None
    for d in SRC: tree = out(*(["./new", "checkpoint", "save", "-store", S, d] + ([tree] if tree else [])))["root"]["tree"]
    open(S + ".tree", "w").write(tree)
T = open(S + ".tree").read()
def serve(b, s, port): subprocess.run(["bash", "serve.sh", b, s, str(port)], check=True)
def cpu(port): return sum(map(int, open(f"/proc/{open(f'pid.{port}').read().strip()}/stat").read().rsplit(")", 1)[1].split()[11:13])) / 100
def ctl(x): return list(map(int, urllib.request.urlopen("http://127.0.0.1:9209/" + x).read().split()))
rel = subprocess.Popen(["./relay", "127.0.0.1:9201", "127.0.0.1:9200", "127.0.0.1:9209", mbit])
def du(p): return sum(os.lstat(os.path.join(d, f)).st_blocks * 512 for d, _, fs in os.walk(p) for f in fs)
def same(a, b):
    for d, _, fs in os.walk(a):
        for f in fs:
            p = os.path.join(d, f); assert filecmp.cmp(p, os.path.join(b, os.path.relpath(p, a)), shallow=False), p
    assert sum(len(f) for _, _, f in os.walk(a)) == sum(len(f) for _, _, f in os.walk(b)), "extra files"
class M: # one measurement
    def __enter__(s): os.sync(); ctl("reset?cut=" + str(getattr(s, "cut", 0))); s.c = cpu(9200); s.h = 0; s.t = 0; return s
    def run(s, *a, ok=True):
        r0 = resource.getrusage(resource.RUSAGE_CHILDREN); t = time.time(); p = subprocess.run(a, capture_output=True, text=True); s.t += time.time() - t
        r1 = resource.getrusage(resource.RUSAGE_CHILDREN); s.h += r1.ru_utime + r1.ru_stime - r0.ru_utime - r0.ru_stime
        assert (p.returncode == 0) == ok, p.stderr; return json.loads(p.stdout) if ok else p.stderr
    def __exit__(s, *a): s.rx, s.tx, s.n = ctl("count"); s.c = cpu(9200) - s.c
rows = {}
def note(case, arm, m, written, extra=""): rows.setdefault((case, arm), []).append((m.rx / 1e6, m.t, m.c, m.h, written / 1e6, extra))
EP = ["-endpoint", "http://127.0.0.1:9201"]
def restore(m, gen, d, *f, ok=True): return m.run("./new", "checkpoint", "restore", *EP, "-gen", str(gen), "-out", d, *f, T, ok=ok)
def ext(r): return " ".join(f"{k}={r[k]/1e6:.1f}" for k in ("bytes_unchanged", "bytes_from_host", "bytes_fetched", "bytes_as_ranges", "unproven_bytes") if r.get(k))
def new(case, gen, d, *f, want=None):
    with M() as m: r = restore(m, gen, d, *f)
    if want is None: same(SRC[gen - 1], d)
    note(case, "new", m, r["bytes_written"], ext(r)); return r
def pin(case, gen, d, hs, first): # the pin: a store on the host, served to receive, then read offline
    if first: shutil.rmtree(hs, ignore_errors=True)
    b = du(hs); serve("./pin", hs, 9202); h = cpu(9202)
    with M() as m:
        m.run("./pin", "transfer", "-from", "http://127.0.0.1:9201", "-to", "http://127.0.0.1:9202", "-tree", T, "-gen", str(gen)); h = cpu(9202) - h
        serve("-", hs, 9202); shutil.rmtree(d, ignore_errors=True); r = m.run("./pin", "checkpoint", "restore", "-store", hs, "-gen", str(gen), "-out", d, T)
    m.h += h; same(SRC[gen - 1], d); note(case, "pin", m, r["bytes_written"] + du(hs) - b)
def arms(*f):
    for x in random.sample(f, len(f)): x()
serve("./new", S, 9200)
try:
    for r in range(rounds):
        shutil.rmtree(W, ignore_errors=True); os.makedirs(W); ro = lambda n: f"{W}/{n}"; hs = ro("hs")
        if "cold" in cases: arms(lambda: new("cold", 2, ro("a")), lambda: pin("cold", 2, ro("p"), hs, True))
        if "layouts" in cases:
            new("cold", 1, ro("a")); pin("cold", 1, ro("p"), hs, True)
            for g in (2, 3, 4): arms(lambda: new(f"to {LAY[g-1]}", g, ro("a"), "-update", "-delete"), lambda: pin(f"to {LAY[g-1]}", g, ro("p"), hs, False))
            new("nothing changed", 4, ro("a"), "-update")
        if "ranks" in cases:
            with M() as m: restore(m, 2, ro("r"))
            f = sorted(os.listdir(ro("r")))[len(os.listdir(ro('r'))) // 2]; os.remove(ro("r/" + f)); print("rank", f, os.path.getsize(f"{SRC[1]}/{f}") / 1e6, "MB")
            new("one rank lost", 2, ro("r"), "-update"); new("one host's rank", 2, ro("o"), "-files", f, want=0)
            assert filecmp.cmp(ro("o/" + f), f"{SRC[1]}/{f}", shallow=False) and os.listdir(ro("o")) == [f]
        if "steps" in cases:
            new("cold", 1, ro("a")); pin("cold", 1, ro("p"), hs, True)
            arms(lambda: new("next step", 2, ro("a"), "-update"), lambda: pin("next step", 2, ro("p"), hs, False))
            shutil.rmtree(ro("a")); shutil.copytree(SRC[0], ro("a")) # named by hand, as its own job wrote it
            new("frozen trunk", 3, ro("t"), "-have", f"{ro('a')}={T}@1"); pin("frozen trunk", 3, ro("p"), hs, False)
        if "cut" in cases:
            m = M(); m.cut = os.path.getsize(f"{SRC[1]}/{sorted(os.listdir(SRC[1]))[0]}") * 3
            with m: restore(m, 2, ro("c"), ok=False)
            assert not os.path.exists(ro("c")); print("cut after", m.rx / 1e6, "MB"); r = new("after a cut", 2, ro("c")); assert r["resumed"]
        assert not [f for f in os.listdir(W) if f.startswith(".zeros3")]
finally:
    rel.terminate(); serve("-", S, 9200); serve("-", S, 9202); shutil.rmtree(W, ignore_errors=True)
print(f"{state}, {mbit} Mbit/s, {rounds} rounds, medians: received MB | wall s | CPU s server, host | written MB")
for (c, a), v in rows.items(): print(f"  {c:16s} {a:4s} {st.median(x[0] for x in v):7.1f} | {st.median(x[1] for x in v):6.2f} | {st.median(x[2] for x in v):5.2f} {st.median(x[3] for x in v):5.2f} | {st.median(x[4] for x in v):7.1f}  {v[-1][5]}")
