"""sum47.py RUN.jsonl: per family/mode/arm medians of maintenance CPU (s), bytes written, final st_blocks,
integrated allocation (sum of per-epoch allocations), and copied records."""
import json, sys, statistics as st, collections
rows = collections.defaultdict(list)
for l in open(sys.argv[1]):
    r = json.loads(l); E = r["epochs_detail"]; g = lambda k: sum(e.get(k, 0) or 0 for e in E)
    rows[(r["family"], "cold" if r["cold"] else "warm", r["arm"])].append(dict(cpu=r["maint_cpu_s"], wr=r["maint_write_bytes"],
        alloc=E[-1]["alloc"], bt=r["byte_epochs"], plain=g("plain"), preset=g("preset"), tr=g("transported") + g("rb_transported"),
        ref=g("refused") + g("rb_refused"), hist=r["read_history"], cur=r["read_current"]))
print("family\tmode\tarm\tn\tcpu_s\twrite_MB\tfinal_alloc\tbyte_epochs_MB\tplain\tpreset\tcold_tr\trefused\tcpu/base\talloc/base")
for (f, m, a), v in sorted(rows.items()):
    med = lambda k: st.median(x[k] for x in v)
    b = rows.get((f, m, "base"))
    rb = lambda k: med(k) / st.median(x[k] for x in b) if b and st.median(x[k] for x in b) else float("nan")
    print(f"{f}\t{m}\t{a}\t{len(v)}\t{med('cpu'):.2f}\t{med('wr')/1e6:.2f}\t{med('alloc'):.0f}\t{med('bt')/1e6:.1f}\t{med('plain'):.0f}\t{med('preset'):.0f}\t{med('tr'):.0f}\t{med('ref'):.0f}\t{rb('cpu'):.3f}\t{rb('alloc'):.4f}")
