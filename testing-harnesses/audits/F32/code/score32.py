"""score32.py: score H1-H7 of code/FROZEN.md from the run files (raw/runs). Thresholds as frozen."""
import sys, os, re, subprocess, glob
RUNS = sys.argv[1]
fams = ["c-tgz","c-sdist","c-gotgz","c-goelf","c-wheel","c-model","c-parquet","c-sqlite","ctl-rand"]
tab = subprocess.run([sys.executable, "-I", os.path.join(os.path.dirname(__file__), "table32.py")] + sorted(glob.glob(RUNS+"/*.txt")), capture_output=True, text=True).stdout.splitlines()
hdr = tab[0].split("\t"); R = {}
for l in tab[1:]:
    r = dict(zip(hdr, l.split("\t"))); R[(r["fam"], r["tag"])] = r
def num(f, t, c):
    v = R.get((f, t), {}).get(c, "")
    try: return float(v)
    except ValueError: return None
def outdig(f, t):
    for p in glob.glob(f"{RUNS}/{f}.*.{t}.txt"):
        for l in open(p, errors="replace"):
            if l.startswith("F32OUT"): return re.search(r"digest=(\S+)", l).group(1)
def applies(f): return any(k in R.get((f,"A1"),{}).get("forms","") for k in ("rep","delta"))
def v(ok): return "pass" if ok else ("n/a" if ok is None else "FAIL")
out = []
for f in fams:
    if any((f,t) not in R or not R[(f,t)].get("s1") for t in ("A0","A1","A2","A3","A4","A5")): out.append(f"{f}\tincomplete"); continue
    a = {t: num(f,t,"s1") for t in ("A0","A1","A2","A3","A4","A5","A6")}
    a1s2 = num(f,"A1","s2"); ap = applies(f)
    h1 = (a["A1"] >= 1.30*a1s2) if ap else None
    h2a = (a["A2"] <= 1.10*a1s2) if ap else None
    h2b = a["A2"] <= 1.01*a["A1"]
    h2c = abs(a["A3"]-a["A0"]) <= 0.02*a["A0"] if a["A3"] is not None else None
    chk = all(R[k].get("check","").endswith(":ok") for k in R if k[0]==f)
    h4 = outdig(f,"A1") == outdig(f,"A2")
    p1, p2 = num(f,"A1","r4k_warm_p50"), num(f,"A2","r4k_warm_p50")
    h5 = (p2 <= 1.25*p1) if (p1 and p2) else None
    u2, u4 = num(f,"A2","units_per_read"), num(f,"A4","units_per_read")
    q2, q4 = num(f,"A2","r4k_warm_p50"), num(f,"A4","r4k_warm_p50")
    h6 = (u4 <= 0.60*u2 and q4 <= 0.70*q2 and a["A4"] <= 1.02*a["A2"]) if (u2 and u4 is not None and q2 and q4) else None
    line = f"{f}\tapplies={ap}\tH1={v(h1)} ({a['A1']/a1s2:.2f}x)\tH2a={v(h2a)}" + (f" ({a['A2']/a1s2:.3f}x)" if ap else "")
    line += f"\tH2b={v(h2b)} ({a['A2']/a['A1']:.3f}x)\tH2c={v(h2c)}" + (f" ({a['A3']/a['A0']:.3f}x)" if a['A3'] else "")
    line += f"\tH3={v(chk)}\tH4={v(h4)}\tH5={v(h5)}" + (f" ({p2/p1:.2f}x)" if h5 is not None else "")
    line += f"\tH6={v(h6)}" + (f" (units {u4/u2:.2f}x, p50 {q4/q2:.2f}x, bytes {a['A4']/a['A2']:.3f}x)" if h6 is not None else "")
    if f == "c-model" and a["A6"] is not None:
        p0, p6 = num(f,"A0","r4k_warm_p50"), num(f,"A6","r4k_warm_p50")
        out.append(line); line = f"c-model\tH7: p50 {p6/p0:.3f}x, s1 {a['A6']/a['A0']:.4f}x (stored/read: see F32AMP)"
    out.append(line)
print("\n".join(out))
