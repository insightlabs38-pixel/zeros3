#!/usr/bin/env python3
"""F20 lane analysis. Reads lane-*.jsonl and pclog-*.txt from a lanes directory and writes:
  lanes.tsv       one row per lane: optimize CPU/wall totals, per-phase CPU, cache peak/final bytes, store alloc,
                  hits/misses per kind, canary counters, plan identity against a reference lane
  epochs.tsv      one row per lane x epoch: optimize CPU, wall, hits, misses, cache bytes, plan digest
  misses.tsv      one row per lane x kind x reason: miss attribution from the plan-cache event log
Miss reasons (from the key and its semantic shadow, i.e. the same inputs with no code identity):
  compulsory   shadow key never computed before in this lane
  identity     shadow key computed before under a different code identity (executable or producer digest)
  evicted-complete / evicted-budget   same real key written before, evicted by a complete pass / budget trim
  purged       same real key removed by a canary purge
  evicted-value same real key evicted mid-pass by research patch 4 (value-ranked eviction)
  lost         same real key written before, gone without a logged eviction (overwritten, or never written: skip/big)
  canary       forced miss by the upgrade canary (recomputed and compared)
usage: python3 -I analyze.py LANES_DIR [REF_LANE_FOR_PLANS=off-cur]"""
import collections, json, os, sys
D = sys.argv[1]
REF = sys.argv[2] if len(sys.argv) > 2 else "off-cur"
lanes = sorted(f[5:-6] for f in os.listdir(D) if f.startswith("lane-") and f.endswith(".jsonl"))
recs = {l: [json.loads(x) for x in open(os.path.join(D, f"lane-{l}.jsonl"))] for l in lanes}
KINDS = [("F", "feature"), ("D", "shortlist"), ("E", "estimate"), ("P", "option"), ("L", "layout"), ("S", "settled"),
         ("R", "read"), ("N", "canon")]

def plans(l):
    return {r["epoch"]: r.get("plan_sha") for r in recs[l] if r.get("phase") == "optimize"}

def misses(l):
    p = os.path.join(D, f"pclog-{l}.txt")
    out = collections.Counter()
    if not os.path.exists(p):
        return out
    seen_sk = {}      # shadow key -> real key last computed under
    written = set()   # real keys written
    gone = {}         # real key prefix -> how it left
    complete_pass = False
    passbuf = []
    for line in open(p):
        f = line.split()
        if not f:
            continue
        if f[0] == "pass":
            passbuf = []
            continue
        op = f[0]
        if op == "end":
            complete = f[-1] == "true"
            for (kind, k) in passbuf:  # evictions logged before end: classify now
                gone[k] = "evicted-complete" if complete else "evicted-budget"
            passbuf = []
            continue
        if op == "vevict":  # research patch 4: evicted mid-pass to admit a higher-ranked kind
            gone[f[2]] = "evicted-value"
            continue
        if op in ("evict", "purge"):
            if op == "purge":
                gone[f[2]] = "purged"
            else:
                passbuf.append(("-", f[2]))
            continue
        kind, k, sk = f[1], f[2], f[3]
        if op in ("miss",):
            if sk not in seen_sk:
                why = "compulsory"
            elif seen_sk[sk] != k:
                why = "identity"
            else:
                why = gone.get(k, "lost")
            out[(kind, why)] += 1
        elif op == "canary":
            out[(kind, "canary")] += 1
        elif op == "corrupt":
            out[(kind, "corrupt")] += 1
        elif op == "hit":
            out[(kind, "hit")] += 1
        if op in ("put", "hit", "skip", "big"):
            seen_sk[sk] = k
            if op == "put":
                written.add(k)
                gone.pop(k, None)
    return out

ref = plans(REF) if REF in recs else {}
with open(os.path.join(D, "lanes.tsv"), "w") as lt, open(os.path.join(D, "epochs.tsv"), "w") as et, \
        open(os.path.join(D, "misses.tsv"), "w") as mt:
    hdr = ["lane", "opt_cpu_s", "opt_wall_s", "maint_cpu_s", "apply_cpu_s", "cache_peak", "cache_final", "alloc_final",
           "hits", "misses", "written_bytes", "evicted", "canary_checked", "canary_failed", "canary_purged",
           "plan_epochs", "plan_same_as_" + REF, "plan_diff_epochs"]
    lt.write("\t".join(hdr) + "\n")
    et.write("lane\tepoch\tbin\topt_cpu_s\topt_wall_s\thits\tmisses\tcache\tplan_sha\tsame_as_ref\n")
    mt.write("lane\tkind\treason\tcount\n")
    for l in lanes:
        R = recs[l]
        opt = [r for r in R if r.get("phase") == "optimize"]
        mnt = [r for r in R if r.get("phase") in ("gc", "repack", "compact")]
        app = [r for r in R if r.get("kind") == "F20_APPLY"]
        end = [r for r in R if r.get("phase") == "end"]
        hits = misses_ = wb = ev = cc = cf = cp = 0
        for r in opt:
            ru = r.get("reuse") or {}
            h = sum(v for k, v in ru.items() if k.endswith("_hits"))
            m = sum(v for k, v in ru.items() if k.endswith("_misses"))
            hits += h; misses_ += m
            wb += ru.get("written_bytes", 0); ev += ru.get("evicted", 0)
            cc += ru.get("f20_canary_checked", 0); cf += ru.get("f20_canary_failed", 0); cp += ru.get("f20_canary_purged", 0)
            same = "" if not ref else str(ref.get(r["epoch"]) == r.get("plan_sha"))
            et.write(f"{l}\t{r['epoch']}\t{r['bin']}\t{r['cpu_s']:.3f}\t{r['wall_s']:.3f}\t{h}\t{m}\t{r['plancache']}\t"
                     f"{r.get('plan_sha')}\t{same}\n")
        pl = {r["epoch"]: r.get("plan_sha") for r in opt}
        diff = [e for e in sorted(pl) if ref and ref.get(e) != pl[e]]
        row = [l, f"{sum(r['cpu_s'] for r in opt):.2f}", f"{sum(r['wall_s'] for r in opt):.2f}",
               f"{sum(r['cpu_s'] for r in mnt):.2f}", f"{sum(r['cpu_s'] for r in app):.2f}",
               str(max((r["plancache"] for r in opt), default=0)), str(end[0]["plancache"] if end else ""),
               str(end[0]["alloc"] if end else ""), str(hits), str(misses_), str(wb), str(ev), str(cc), str(cf), str(cp),
               str(len(pl)), str(len(pl) - len(diff)) if ref else "", ",".join(map(str, diff))]
        lt.write("\t".join(row) + "\n")
        for (kind, why), n in sorted(misses(l).items()):
            mt.write(f"{l}\t{kind}\t{why}\t{n}\n")
print(open(os.path.join(D, "lanes.tsv")).read())
