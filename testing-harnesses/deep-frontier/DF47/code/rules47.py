"""rules47.py RUN.jsonl FAILCOUNT [h47b]: evaluate DF47's frozen rules (FROZEN.md). With h47b, R3 is the h47b rule."""
import json, sys, math, statistics as st, collections
runs = collections.defaultdict(list)
for l in open(sys.argv[1]):
    r = json.loads(l); E = r["epochs_detail"]
    runs[(r["family"], "cold" if r["cold"] else "warm", r["arm"])].append(dict(cpu=r["maint_cpu_s"], wr=r["maint_write_bytes"],
        alloc=E[-1]["alloc"], files=E[-1]["files"], bt=r["byte_epochs"], p99=r["get_p99_us"], dead=r.get("audit_dead_windows", -1),
        copies=sum((e.get("plain") or 0) + (e.get("preset") or 0) for e in E)))
H47B = len(sys.argv) > 3 and sys.argv[3] == "h47b"
fails = int(sys.argv[2]) if len(sys.argv) > 2 else 0
fams = sorted({f for f, _, _ in runs}); out = []; ok = {}
med = lambda f, m, a, k: st.median(x[k] for x in runs[(f, m, a)])
gm = lambda xs: math.exp(sum(map(math.log, xs)) / len(xs))
reps = {k: len(v) for k, v in runs.items()}
ok["R1"] = fails == 0 and len(set(reps.values())) == 1
out.append(f"R1 exact reads + verify -deep, all runs complete: fails={fails} runs/cell={sorted(set(reps.values()))} -> {'PASS' if ok['R1'] else 'FAIL'}")
dead = [x["dead"] for (f, m, a), v in runs.items() if a == "cand" for x in v]
ok["R2"] = all(d == 0 for d in dead)
basedead = {(f, m): [x["dead"] for x in runs[(f, m, "base")]] for f in fams for m in ("warm", "cold")}
out.append(f"R2 cand dead-only context windows = 0 in every run: max={max(dead)} -> {'PASS' if ok['R2'] else 'FAIL'}  (base: {basedead})")
def cpu_rule(name, mode, ref, gmax, each, absl):
    rs, good = [], True
    for f in fams:
        c, b = med(f, mode, "cand", "cpu"), med(f, mode, ref, "cpu")
        rs.append(c / b); e = c / b <= each or c - b <= absl; good &= e
        out.append(f"  {name} {f} {mode}: cand {c:.2f} s / {ref} {b:.2f} s = {c/b:.3f} ({'ok' if e else 'over'})")
    g = gm(rs); good &= g <= gmax; ok[name] = good
    out.append(f"{name} {mode} CPU vs {ref}: geomean {g:.3f} <= {gmax}, each <= {each} or +{absl} s -> {'PASS' if good else 'FAIL'}")
if not H47B:
    cpu_rule("R3", "warm", "base", 0.92, 1.08, 0.15)
else:  # h47b R3: families where cand copies records gain; the rest do not regress beyond noise
    good, rs = True, []
    for f in fams:
        c, b = med(f, "warm", "cand", "cpu"), med(f, "warm", "base", "cpu"); rs.append(c / b)
        copying = med(f, "warm", "cand", "copies") > 0
        e = (c / b <= 0.95) if copying else (c / b <= 1.08 or c - b <= 0.15); good &= e
        out.append(f"  R3 {f} warm: cand {c:.2f} s / base {b:.2f} s = {c/b:.3f} copies={copying} ({'ok' if e else 'over'})")
    g = gm(rs); good &= g <= 1.0; ok["R3"] = good
    out.append(f"R3 (h47b) warm CPU: copying families <= 0.95, others <= 1.08 or +0.15 s, geomean {g:.3f} <= 1.0 -> {'PASS' if good else 'FAIL'}")
cpu_rule("R4", "cold", "nocarry", 1.03, 1.10, 0.30)
for f in fams:
    out.append(f"  R4b (disclosed) {f} cold: cand/base CPU {med(f,'cold','cand','cpu')/med(f,'cold','base','cpu'):.3f}")
good = True; tc = tb = 0
for f in fams:
    for m in ("warm", "cold"):
        a, b = med(f, m, "cand", "alloc"), med(f, m, "base", "alloc"); tc += a; tb += b
        x, y = med(f, m, "cand", "bt"), med(f, m, "base", "bt")
        e = a / b <= 1.010 and x / y <= 1.010; good &= e
        out.append(f"  R5 {f} {m}: final alloc {a/b:.4f}, byte-epochs {x/y:.4f} ({'ok' if e else 'over'})")
good &= tc / tb <= 1.003; ok["R5"] = good
out.append(f"R5 bytes: each final/byte-epochs <= 1.010, aggregate final {tc/tb:.4f} <= 1.003 -> {'PASS' if good else 'FAIL'}")
good = True
for f in fams:
    for m in ("warm", "cold"):
        r = med(f, m, "cand", "wr") / max(1, med(f, m, "base", "wr")); e = r <= 1.03 or med(f, m, "cand", "wr") - med(f, m, "base", "wr") <= 1 << 20
        good &= e; out.append(f"  R6 {f} {m}: write bytes {r:.4f} ({'ok' if e else 'over'})")
ok["R6"] = good; out.append(f"R6 maintenance write bytes each <= 1.03 (or +1 MiB) -> {'PASS' if good else 'FAIL'}")
good = True
for f in fams:
    for m in ("warm", "cold"):
        r = med(f, m, "cand", "p99") / med(f, m, "base", "p99"); e = r <= 1.30; good &= e
        out.append(f"  R7 {f} {m}: GET p99 {r:.3f} ({'ok' if e else 'over'})")
ok["R7"] = good; out.append(f"R7 final GET p99 each <= 1.30 -> {'PASS' if good else 'FAIL'}")
good = True
for f in fams:
    for m in ("warm", "cold"):
        a, b = med(f, m, "cand", "files"), med(f, m, "base", "files"); e = a <= 1.05 * b + 2; good &= e
        out.append(f"  R8 {f} {m}: files {a:.0f} vs {b:.0f} ({'ok' if e else 'over'})")
ok["R8"] = good; out.append(f"R8 store files each <= 1.05x + 2 -> {'PASS' if good else 'FAIL'}")
print("\n".join(out)); print("SUMMARY", " ".join(f"{k}={'PASS' if v else 'FAIL'}" for k, v in ok.items()))
