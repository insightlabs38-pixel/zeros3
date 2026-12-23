#!/usr/bin/env python3
"""sum.py FILE...: medians per case and arm of the lab's rows."""
import json, sys, statistics as st
from collections import defaultdict
rows = defaultdict(list)
for f in sys.argv[1:]:
    for l in open(f):
        r = json.loads(l)
        rows[(r["exp"], r.get("case", ""), r["arm"])].append(r)
def med(rs, k, d=1): return st.median(r[k] / d for r in rs) if all(k in r for r in rs) else float("nan")
M = 1e6
last = None
for (exp, case, arm), rs in sorted(rows.items()):
    if exp == "life":
        if last != case:
            print(f"\n{case}: {rs[0]['passes']} passes, {rs[0]['store_packs']} packs of {med(rs,'pack_bytes',M):.1f} MB, store {med(rs,'store_alloc',M):.1f} MB")
            print(f"{'arm':12}{'n':>2} {'metaMB':>7}{'files':>6}{'written':>8}{'alloc':>7}{'read':>7}{'packs':>6}{'root':>6} {'meta ms':>8}{'setsW':>7}{'domMB':>7}{'cpu s':>7}{'wall s':>7} | {'restore':>7}{'meta':>6}{'pack':>6}{'verify':>7}{'cp':>6}{'cp+ver':>7}")
            last = case
        print(f"{arm:12}{len(rs):2} {med(rs,'meta_bytes',M):7.2f}{med(rs,'meta_files'):6.0f}{med(rs,'meta_written',M):8.2f}{med(rs,'meta_alloc',M):7.2f}{med(rs,'meta_read',M):7.1f}{med(rs,'meta_packs_max'):6.0f}{med(rs,'root_bytes'):6.0f} {med(rs,'meta_ms'):8.0f}{med(rs,'set_written',M):7.1f}{med(rs,'domains_alloc',M):7.1f}{med(rs,'cpu_ms',1e3):7.1f}{med(rs,'wall_ms',1e3):7.1f} |"
              + "".join(f"{med(rs,k):{w}.0f}" for k, w in (("restore_ms",7),("restore_meta_ms",6),("restore_pack_ms",6),("restore_verify_ms",7),("cp_ms",6),("cp_verify_ms",7))))
    else:
        if last != exp: print("\nforeground"); last = exp
        print(f"{arm:12}{len(rs):2} " + " ".join(f"{k}={med(rs,k):.3g}" for k in ("puts","p50_ms","p99_ms","p999_ms","max_ms","cpu_ms","generations","max_hold_us","meta_ms","meta_written")))
