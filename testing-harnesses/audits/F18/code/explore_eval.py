#!/usr/bin/env python3
"""Post-holdout exploratory lanes (code/run_explore.sh): per lane final authoritative bytes, planned objective, optimize
CPU, search seconds, level-start and gate stats, exactness; deltas vs the family's default lane.
usage: explore_eval.py RAW_DIR"""
import collections, json, os, re, sys
RAW = sys.argv[1]


def load(fn):
    L = collections.OrderedDict()
    p = os.path.join(RAW, fn)
    if not os.path.exists(p):
        return L
    for line in open(p):
        d = json.loads(line)
        lab = d.get("label")
        if not lab:
            continue
        e = L.setdefault(lab, {"ok": True, "bad": 0})
        ph = d.get("phase")
        if ph in ("authority:optimize", "gc", "repack", "compact", "verify") and d.get("rc") not in (0, None):
            e["ok"] = False
        if ph == "authority:optimize":
            e["cpu"] = d["cpu_s"]
            j = os.path.join(RAW, f"{fn}.{lab}.optimize.json")
            if os.path.exists(j):
                r = json.load(open(j))
                e.update(obj=r["planned"]["objective"], search=r.get("search_seconds"), evals=r.get("evals"))
            s = os.path.join(RAW, f"{fn}.{lab}.optimize.stderr")
            if os.path.exists(s):
                t = open(s).read()
                m = re.search(r"F18_LEVEL parts=(\d+) evals=(\d+) improved=(\d+) gain=(\d+)", t)
                if m:
                    e["level"] = "parts %s sel %s impr %s" % m.groups()[:3]
                m = re.search(r"added=(\d+)", t)
                if m:
                    e["added"] = int(m.group(1))
        elif ph == "verify":
            e["final"] = d["alloc_auth"]
            e["vok"] = any("OK" in x for x in d.get("verify_tail", []))
        elif ph == "readtest":
            e["rok"] = d.get("rc") == 0
        elif d.get("kind") == "F18_READ":
            e["bad"] += d["mismatch"] + d["read_errors"]
    return L


def table(L):
    print(f"{'lane':26}{'final':>12}{'vs def':>8}{'objective':>13}{'vs def':>8}{'opt CPU':>8}{'search s':>9}"
          f"{'added':>6}  level start / exact")
    base = {}
    for lab, e in L.items():
        fam = lab.split(":")[0]
        if lab.endswith(":default"):
            base[fam] = e
        b = base.get(fam, {})
        df = f"{100 * (e['final'] / b['final'] - 1):+7.2f}%" if b.get("final") and e.get("final") else "       -"
        do = f"{100 * (e['obj'] / b['obj'] - 1):+7.2f}%" if b.get("obj") and e.get("obj") else "       -"
        exact = e["ok"] and e.get("vok", False) and e.get("rok", False) and e["bad"] == 0
        print(f"{lab:26}{e.get('final', 0):12,}{df}{e.get('obj', 0):13,.0f}{do}{e.get('cpu', 0):8.1f}"
              f"{e.get('search') or 0:9.2f}{str(e.get('added', '-')):>6}  {e.get('level', '-')} / {exact}")


print("== per family"); table(load("explore-fam.jsonl"))
print("\n== whole stores (compare with raw/holdout.jsonl default/limoff/union and dev limoff)"); table(load("explore.jsonl"))
