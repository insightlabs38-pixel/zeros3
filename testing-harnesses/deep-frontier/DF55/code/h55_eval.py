# h55_eval.py CONFDIR: apply the frozen DF55 h55 rules (LEDGER.md "Frozen h55") to the lane receipts.
import json, os, re, statistics, sys, glob, collections
d = sys.argv[1]
M = collections.defaultdict(list)  # (regime, lane, variant) -> [(rep, wall, rss_kb, rc, gets, gbytes)]
fails = []
for p in sorted(glob.glob(os.path.join(d, "*.meas"))):
    tag = os.path.basename(p)[:-5]
    reg, rep, var, lane = re.match(r"(\w+)-r(\d+)-(\w+)-(\w+)$", tag).groups()
    m = json.load(open(p))
    gets = gb = None
    tp = os.path.join(d, tag + ".trace")
    if os.path.exists(tp):
        t = json.load(open(tp)); gets = t.get("verbs", {}).get("GET", 0); gb = t.get("resp_bytes", 0)
    M[(reg, lane, var)].append((int(rep), m["wall_s"], m["maxrss_kb"], m["rc"], gets, gb))
    if m["rc"] != 0:
        fails.append("%s rc=%d" % (tag, m["rc"]))
    cp = os.path.join(d, tag + ".check")
    if os.path.exists(cp):
        c = open(cp).read()
        for k in ("bad", "read_rc", "verify_rc", "verify_corrupt", "verify_missing", "verify_invalid"):
            for v in re.findall(r"\b%s=(\d+)" % k, c):
                if v != "0":
                    fails.append("%s %s=%s" % (tag, k, v))
med = lambda xs: statistics.median(xs) if xs else float("nan")
def ratio(reg, lane, idx):
    a, b = M.get((reg, lane, "CAND"), []), M.get((reg, lane, "INC"), [])
    if not a or not b: return None, None, None
    ca, ib = med([x[idx] for x in a if x[idx] is not None]), med([x[idx] for x in b if x[idx] is not None])
    return ca, ib, (ca / ib if ib else float("inf"))
out = []
def rule(name, ok, detail):
    out.append("%s %s %s" % (name, "PASS" if ok else "FAIL", detail))
rule("R1", not fails, "exact: %d lane receipts; failures: %s" % (sum(len(v) for v in M.values()), fails or "none"))
H80 = os.environ.get("R80", "h80"); H0 = os.environ.get("R0", "h0"); HJ = os.environ.get("RJ", "hj")
for reg, lane, lim, name in [(H80, "recall", .20, "R2"), (H80, "restore", .25, "R2"), (H80, "verifydeep", .50, "R3"),
                             (H80, "tiermove", .90, "R4"), (H80, "scrub", .90, "R4")]:
    c, i, r = ratio(reg, lane, 1)
    rule(name, r is not None and r <= lim, "%s %s wall CAND %.2f s / INC %.2f s = %.3f (<= %.2f)" % (reg, lane, c or 0, i or 0, r or 0, lim))
for lane in ("recall", "tiermove", "scrub", "verifydeep", "backup", "restore"):
    c, i, r = ratio(H0, lane, 1)
    rule("R5", r is not None and r <= 1.15, H0 + " %s wall %.2f / %.2f = %.3f (<= 1.15)" % (lane, c or 0, i or 0, r or 0))
for lane in (("recall", "verifydeep", "restore") if HJ else ()):
    c, i, r = ratio(HJ, lane, 1)
    rule("R5", r is not None and r <= 1.00, HJ + " %s wall %.2f / %.2f = %.3f (<= 1.00, one rep)" % (lane, c or 0, i or 0, r or 0))
for lane, lim in (("recall", .05), ("verifydeep", .10)):
    c, i, r = ratio(H80, lane, 4)
    rule("R6", r is not None and r <= lim, H80 + " %s GETs %s / %s = %.4f (<= %.2f)" % (lane, c, i, r or 0, lim))
for (reg, lane, var) in sorted(M):
    if var != "CAND": continue
    c, i, r = ratio(reg, lane, 2)
    if c is None: continue
    rule("R7", c <= i + 64 * 1024, "%s %s peak RSS CAND %.1f MiB / INC %.1f MiB (+%.1f, <= +64)" % (reg, lane, c / 1024, i / 1024, (c - i) / 1024))
print("\n".join(out))
print("\nper lane medians (wall s, peak RSS MiB, GETs, GET MB):")
for k in sorted(M):
    v = M[k]
    print("%-4s %-10s %-4s n=%d wall %8.2f rss %6.1f gets %s bytes %s  walls=%s" % (k[0], k[1], k[2], len(v), med([x[1] for x in v]), med([x[2] for x in v]) / 1024,
          med([x[4] for x in v if x[4] is not None]) if any(x[4] is not None for x in v) else "-",
          "%.1f" % (med([x[5] for x in v if x[5] is not None]) / 1e6) if any(x[5] is not None for x in v) else "-", [round(x[1], 2) for x in sorted(v)]))
