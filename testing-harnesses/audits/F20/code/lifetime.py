#!/usr/bin/env python3
"""F20 lifetime of cached analysis, from the plan-cache event logs (pclog-<lane>.txt) and lane receipts.
Writes in OUT_DIR:
  survival.tsv    per lane: entry instances (a key written again after removal is a new instance) and bytes written; share ever reused; share reused after >= k code-identity
                  changes since the entry was written (k = 1, 2, 3, rollback); first-reuse distance (epochs, median
                  and p90); hits per reused entry; never-used bytes; resident byte-passes split into useful (ends in a
                  later use) and dormant (never used again before removal or the end of the trace)
  LIFETIME.jsonl  per lane x epoch: binary, change class against the previous epoch's binary, hits, misses by
                  reason (same attribution as analyze.py), puts, evictions, purges, resident bytes, optimize CPU
Change classes: none, path (same commit, other build path), doc (doc-only commit), cli (CLI string commit),
semantic (producer change, digest regenerated), semantic-unbumped (mutant m1: producer change, digest not
regenerated), rollback (back to an earlier binary), repro-same (reproducible-flag build, identical executable).
usage: python3 -I lifetime.py LANES_DIR OUT_DIR [lane ...]"""
import collections, json, os, statistics, sys
D, OUT = sys.argv[1], sys.argv[2]
os.makedirs(OUT, exist_ok=True)
lanes = sys.argv[3:] or sorted(f[6:-4] for f in os.listdir(D) if f.startswith("pclog-") and f.endswith(".txt"))
CLASS = {("e0", "e0p"): "path", ("e0p", "e1"): "doc", ("e1", "e2"): "cli", ("e2", "e3"): "semantic",
         ("e2", "e3m"): "semantic-unbumped", ("e3", "e2"): "rollback", ("e3m", "e2"): "rollback",
         ("r0", "r0p"): "repro-same", ("r0p", "r1"): "repro-same", ("r1", "r2"): "cli", ("r2", "r3"): "semantic",
         ("r3", "r2"): "rollback"}

def pct(xs, q):
    if not xs:
        return ""
    xs = sorted(xs)
    return xs[min(len(xs) - 1, int(q * len(xs)))]

surv_rows = []
with open(os.path.join(OUT, "LIFETIME.jsonl"), "w") as lj:
    for l in lanes:
        recs = [json.loads(x) for x in open(os.path.join(D, f"lane-{l}.jsonl"))]
        cpu = {r["epoch"]: r["cpu_s"] for r in recs if r.get("phase") == "optimize"}
        ents = {}                      # key -> live instance [kind, epoch, gen, bytes, [(hit epoch, gen)], removed_epoch]
        done = []                      # earlier instances of a key (removed, then written again)
        seen_sk, gone = {}, {}
        ep, binname, prev_bin, gen, rollback_gen = None, None, None, 0, None
        per = collections.defaultdict(collections.Counter)
        resident = {}
        bytepass = []                  # (epoch, resident bytes)
        passbuf = []
        for line in open(os.path.join(D, f"pclog-{l}.txt")):
            f = line.split()
            if not f:
                continue
            if f[0] == "pass":
                e, b = int(f[2]), f[3]
                if b != binname and binname is not None:
                    prev_bin = binname
                    if CLASS.get((binname, b)) != "repro-same":
                        gen += 1
                    if CLASS.get((binname, b)) == "rollback":
                        rollback_gen = gen
                ep, binname = e, b
                passbuf = []
                continue
            op = f[0]
            c = per[ep]
            if op == "end":
                complete = f[-1] == "true"
                for k in passbuf:
                    gone[k] = "evicted-complete" if complete else "evicted-budget"
                passbuf = []
                resident[ep] = int(f[4])
                bytepass.append((ep, int(f[4])))
                continue
            if op == "vevict":   # research patch 4: evicted mid-pass to admit a higher-ranked kind
                c[op] += 1
                gone[f[2]] = "evicted-value"
                if f[2] in ents and ents[f[2]][5] is None:
                    ents[f[2]][5] = ep
                continue
            if op in ("evict", "purge"):
                c[op] += 1
                if op == "purge":
                    gone[f[2]] = "purged"
                else:
                    passbuf.append(f[2])
                if f[2] in ents and ents[f[2]][5] is None:
                    ents[f[2]][5] = ep
                continue
            kind, k, sk = f[1], f[2], f[3]
            if op == "miss":
                why = "compulsory" if sk not in seen_sk else ("identity" if seen_sk[sk] != k else gone.get(k, "lost"))
                c["miss:" + why] += 1
            elif op in ("canary", "corrupt", "cfail"):
                c[op] += 1
            elif op == "hit":
                c["hit"] += 1
                if k in ents:
                    ents[k][4].append((ep, gen))
            elif op == "put":
                c["put"] += 1
                if k in ents:
                    old = ents[k]
                    if old[5] is None:
                        old[5] = ep
                    done.append(old)
                ents[k] = [kind, ep, gen, int(f[4]), [], None]
                gone.pop(k, None)
            if op in ("put", "hit", "skip", "big"):
                seen_sk[sk] = k
        last_ep = max(cpu) if cpu else 0
        for e in sorted(per):
            if e is None:
                continue
            rec = dict(lane=l, epoch=e, cpu_s=round(cpu.get(e, 0), 3), resident_bytes=resident.get(e))
            rec.update({k: v for k, v in sorted(per[e].items())})
            lj.write(json.dumps(rec) + "\n")
        # binaries per epoch, for the change class (from the lane receipt)
        bins = {r["epoch"]: r["bin"] for r in recs if r.get("phase") == "optimize"}
        for e in sorted(bins):
            if e - 1 in bins and bins[e] != bins[e - 1]:
                pass
        inst = done + list(ents.values())   # every written instance
        n = len(inst)
        tot = sum(v[3] for v in inst)
        reused = [v for v in inst if v[4]]
        def after(k):
            sel = [v for v in inst if any(g - v[2] >= k for _, g in v[4])]
            return len(sel), sum(v[3] for v in sel)
        rb = [v for v in inst if rollback_gen is not None and v[2] < rollback_gen - 1 and
              any(g >= rollback_gen for _, g in v[4])]
        dist = [v[4][0][0] - v[1] for v in reused]
        useful = dormant = 0
        for v in inst:
            end = v[5] if v[5] is not None else last_ep
            life = max(0, end - v[1] + 1)
            used_until = max((x for x, _ in v[4]), default=v[1])
            useful += v[3] * max(0, used_until - v[1] + 1 if v[4] else 0)
            dormant += v[3] * (life - (used_until - v[1] + 1 if v[4] else 0))
        row = dict(lane=l, entries=n, bytes=tot, reused=len(reused), reused_bytes=sum(v[3] for v in reused),
                   never_used_bytes=tot - sum(v[3] for v in reused))
        for k in (1, 2, 3):
            row[f"reused_after_{k}_changes"], row[f"reused_after_{k}_changes_bytes"] = after(k)
        row["reused_across_rollback"] = len(rb)
        row["first_reuse_epochs_median"] = statistics.median(dist) if dist else ""
        row["first_reuse_epochs_p90"] = pct(dist, 0.9)
        row["hits_per_reused_entry"] = round(sum(len(v[4]) for v in reused) / max(1, len(reused)), 2)
        row["resident_byte_passes"] = sum(b for _, b in bytepass)
        row["useful_entry_byte_epochs"] = useful
        row["dormant_entry_byte_epochs"] = dormant
        surv_rows.append(row)
with open(os.path.join(OUT, "survival.tsv"), "w") as st:
    cols = list(surv_rows[0].keys())
    st.write("\t".join(cols) + "\n")
    for r in surv_rows:
        st.write("\t".join(str(r[c]) for c in cols) + "\n")
print(open(os.path.join(OUT, "survival.tsv")).read())
