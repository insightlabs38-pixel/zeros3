"""costfit.py TRAIN TEST: fit the CPU of a first whole read to the work its graph asks for.
Input: COST lines of the lab test TestDF127Cost with GOMAXPROCS=1 and DF127_PURGE=1 (single core, caches emptied before
every read, so ms is CPU). Work: MB returned; MB of base pieces decoded, split by how their pins are stored (raw, DEFLATE,
LZRC pack records); MB of programs decoded. Positive weights, least squares of the log ratio; a weight no
object determines stays at its start (LZRC pieces when no pin uses them). ZN7 bodies are left out: their decoder is
not this executor's."""
import re, sys, numpy as np
def load(p):
    R = []
    for l in open(p):
        if l.startswith("COST") and "pMB=" in l and "-st/" not in l:
            v = dict(re.findall(r"(\w[\w/]*)=([\d.]+)", l))
            R.append((l.split("\t")[1], float(v["ms"]), [float(v["MB"])] + [float(v["pMB"]) * float(v[k]) for k in ("raw", "defl", "lzrc")] + [float(v["progKB"]) / 1024]))
    return R
def fit(X, y):  # least squares of the log ratio, by coordinate search over positive weights
    w, step = np.array([1.0, 2, 4, 40, 30])[:X.shape[1]], 2.0
    err = lambda w: (np.log(X @ w / y) ** 2).sum()
    while step > 1.005:
        old = err(w)
        for k in range(len(w)):
            for f in (step, 1 / step):
                v = w.copy(); v[k] = max(v[k] * f, 1e-3)
                if err(v) < err(w): w = v
        if err(w) > old * 0.9999: step = step ** 0.5
    return w
tr, te = load(sys.argv[1]), load(sys.argv[2])
X, y = np.array([r[2] for r in tr]), np.array([r[1] for r in tr])
w = fit(X, y)
print("ms = %.2f/MB returned + base pieces %.2f/MB raw, %.2f/MB DEFLATE, %.2f/MB LZRC + %.1f/MB of programs" % tuple(w))
for name, R in (("train", tr), ("test", te)):
    e = [np.dot(r[2], w) / r[1] for r in R]
    print(name, "n %d predicted/measured: median %.2f, within 25%%: %d, range %.2f-%.2f" % (len(e), np.median(e), sum(0.8 <= x <= 1.25 for x in e), min(e), max(e)))
    for r, x in zip(R, e):
        if not 0.67 <= x <= 1.5: print("   off", r[0], "ms %.1f" % r[1], "work", [round(z, 2) for z in r[2]], "ratio %.2f" % x)
