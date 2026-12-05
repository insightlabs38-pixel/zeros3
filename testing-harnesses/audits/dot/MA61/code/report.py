from pathlib import Path
import csv
import re
R=Path("raw")
def read(p):
    with (R/(p+".tsv")).open() as f:return list(csv.DictReader(f,delimiter="\t"))
def one(rows,**kw):
    return next(r for r in rows if all(r[k]==v for k,v in kw.items()))
def num(x):return int(float(x))
def i(x):return f"{num(x):,}"
def ms(x):return f"{float(x)/1e6:.2f}"
def us(x):return f"{float(x)/1e3:.1f}"
def m(x):return f"{float(x)/1e6:.2f}"
def k(x):return f"{float(x)/1e3:.1f}"
ed=read("edmonds-pairs");o=read("oracle-pairs");a=read("assembly-pairs");n=read("native-perf-pairs")
sk=one(ed,case="nested/224",variant="combined")
dn=one(ed,case="dense/112",variant="combined")
acy=one(ed,case="acyclic/224",variant="combined")
w=one(o,case="wide-sparse-graph",variant="oracle-both")
f=one(o,case="fixed-tail",variant="oracle-both")
vv=one(a,case="2048-alt13",variant="asm")
pp=one(a,case="2048-alt13",variant="parallel")
assembly=(R/"selection.txt").read_text().strip().endswith("assembly=yes")
nt=[]
for z in n:
    nt.append(f"| {z['family']} | {ms(z['stock_ns'])} → {ms(z['selected_ns'])} ms | {k(z['stock_B'])} → {k(z['selected_B'])} kB | {float(z['med_ratio']):.2f}× ({float(z['min_ratio']):.2f}–{float(z['max_ratio']):.2f}) |")
def cyc(fam):
    p=R/f"cycles-{fam}.txt"
    a=next(x for x in p.read_text().splitlines() if "MA61CYCLES " in x)
    return dict(re.findall(r"(\w+)=([^\s]+)",a))
cy=[cyc(f) for f in ("text-wide","ladder-wide","group-true")]
assembly_status="retained in the selected bundle" if assembly else "preserved independently, not selected"
md=f"""# MA61: Exact solver contraction and exhaustive-search storage

**Verdict: EFFECTIVE.** Tested exact closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43, lines 92,695–93,017. Kept stock search order, constraints and format. The changes are solver scratch layout, not a new algorithm or a wider optimizer work cap.

## Contraction and expansion

The solver reused one active edge array, retained only destination/parent links for recovery, and expanded the ordered selection in place. All 264 independent brute-force graphs and 14 larger shape controls matched minimum costs, reachability, stock ordered edge IDs and unchanged inputs. This includes negative weights, ties, parallel edges and nested cycles.

| Kernel, four matched pairs | Stock → candidate time | Allocated/op |
| --- | ---: | ---: |
| Sparse nested, 224 vertices | {ms(sk['stock_ns'])} → {ms(sk['variant_ns'])} ms | {m(sk['stock_B'])} → {m(sk['variant_B'])} MB |
| Dense nested, 112 vertices | {ms(dn['stock_ns'])} → {ms(dn['variant_ns'])} ms | {m(dn['stock_B'])} → {m(dn['variant_B'])} MB |
| Acyclic, 224 vertices | {us(acy['stock_ns'])} → {us(acy['variant_ns'])} µs | {k(acy['stock_B'])} → {k(acy['variant_B'])} kB |

The actual text and size ladder contracted in {cy[0]['contracted']}/{cy[0]['invocations']} and {cy[1]['contracted']}/{cy[1]['invocations']} parts, but the deepest had only {max(num(x['max_depth']) for x in cy)} levels. The grouped release-derived store contracted in {cy[2]['contracted']}/{cy[2]['invocations']} parts. The dense nested reduction does not describe all native plans.

## Scope-local oracle and callsite assembly

Local snapshots avoid copying selections from unrelated partitions; already-fixed current choices do not add recursion levels. The wide-graph/tiny-part kernel allocated {k(w['stock_B'])} kB → {i(w['variant_B'])} B; the mostly-fixed tail fell from {ms(f['stock_ns'])} to {ms(f['variant_ns'])} ms. Ordered choices, exact optimum and state-transition receipts matched. A native scoped run caught an early wrong-dimension prototype that the contiguous tests did not; only the corrected local ordinal path was retained.

Typed edge work at the callsite was {assembly_status}. Its 2,048-node/13-alternative case allocated {m(vv['stock_B'])} → {m(vv['variant_B'])} MB. The optional exact-bit duplicate ablation is separate ({m(pp['variant_B'])} MB in that case). Never drop merely heavier parallel edges for exactness: a control with different original costs ties after floating-point subtraction, and stock keeps the earlier edge identity.

## Native prepared solver

| Store | Solver generation median | Allocated per solve | Paired time ratio, range |
| --- | ---: | ---: | ---: |
"""+ "\n".join(nt)+"""

These runs time solving an already prepared graph, not complete optimization or object reads. Full native scoped and unscoped selections matched; an actual apply published the same 15 records, and verification plus ranged/whole reads remained exact after restart. Focused original tests, race checks, vet and standalone build passed.

See [selected patch](patches/selected.patch), [method](METHOD.md), [reproduction](REPRODUCE.md) and [handoff](NEXT.md). No production branch changes.
"""
Path("README.md").write_text(md)
notes=[
["001","rgEdmonds","Compact contraction links and rewrite active prefix","performance",f"{m(dn['stock_B'])} to {m(dn['variant_B'])} MB dense repeated total with expansion","edmonds-pairs.tsv","PATCH_READY","contract","Validate on latest closed native branch before integration"],
["002","rgEdmonds","Reuse exact ordered expansion indices","resource","Nested sparse allocations fall; identical edge order across tested controls","edmonds-pairs.tsv","PATCH_READY","expand","Keep recovery passes separate from tie ordering"],
["003","rgEval.oracle","Local snapshots and compact eligible recursion","performance",f"{k(w['stock_B'])} kB to {i(w['variant_B'])} B wide/tiny; fixed-tail {ms(f['stock_ns'])} to {ms(f['variant_ns'])} ms","oracle-pairs.tsv","PATCH_READY","oracle-both","Never use full-vector restore on local snapshot"],
["004","rgEval.arborescence","Typed edge/option buffers and local selection slots","resource",f"{m(vv['stock_B'])} to {m(vv['variant_B'])} MB in assembled wide case","assembly-pairs.tsv","PATCH_READY" if assembly else "PROTOTYPE","assemble","Retain global node identity and first equal weight"],
["005","rgEval.arborescence","Optional duplicate parallel edge filtering","research","Only identical IEEE weights can be eliminated without disturbing rounded tie behavior","assembly-pairs.tsv","PROTOTYPE","parallel-edges","Keep separate; no cheaper-only dominance default"],
["006","rgEdmonds;rgEval.oracle;rgEval.arborescence","Selected exact solver scratch composition","performance","Native selection and same 15 applied records with post-restart verification","native-perf-pairs.tsv","PATCH_READY","selected","No extrapolation from dense nested stress to full optimize wall clock"],
]
with (R/"admissions.tsv").open("w",newline="") as z:
    w=csv.writer(z,delimiter="\t",lineterminator="\n")
    w.writerow("id symbols mechanism class effect evidence status patch next".split());w.writerows(notes)
