from pathlib import Path
import csv
rows={(r["case"],r["mode"]):r for r in csv.DictReader(Path("raw/recheck.tsv").open(),delimiter="\t")}
def num(c,m,f): return float(rows[(c,m)][f])
def us(c,m): return f"{num(c,m,'median_ns')/1e3:,.1f}"
def mem(c,m): return f"{num(c,m,'median_B'):,.0f}"
cases=[
("17 versions, one feature","N17/F1/S0/K8"),
("512 versions, one feature","N512/F1/S0/K8"),
("512 versions, dense features","N512/F16/S0/K8"),
("1,024 versions, dense features","N1024/F16/S0/K8"),
("8,192 versions, dense features","N8192/F16/S0/K8"),
("65,536 versions, dense features","N65536/F16/S0/K8"),
("65,536 versions, no feature hits","N65536/F0/S0/K8"),
("65,536 versions, long ineligible tail","N65536/F16/S7/K8"),
("65,536 versions, no eligible bases","N65536/F1/S3/K8"),
]
hdr="""# LR33 exact history-candidate pruning
**EFFECTIVE for long-history candidate ranking; density guard qualified.** Nothing changes persisted scores, plan economics, storage formats, or service defaults. Pinned DF39 and exact MA48 reference; patches and source hashes are preserved.

Read five full primary papers (74 pages): the original threshold proof, two 2025 studies, and two 2026 preprints including November's abc index. The evidence supports exact stopping with tie handling, not a universal win. The local proof accounts for all sketch and indexed contributions before dropping any history-only row. See SOURCES.md and METHOD.md.

| Local ranking fixture (k=8) | MA48 reference µs → LR33 µs | Allocated B/op |
|---|---:|---:|
"""
lines=[]
for label,c in cases:
    assert int(rows[(c,'base')]['pairs'])==int(rows[(c,'density')]['pairs'])==3, c
    lines.append(f"| {label} | {us(c,'base')} → {us(c,'density')} | {mem(c,'base')} → {mem(c,'density')} |")
foot="""

Three alternated one-P paired repetitions for the final matrix. Initial frozen experiments exposed a regression: pruning a dense 512-history lookup cost roughly 2× the reference and nearly doubled its allocation. The final contribution budget refuses that shape and keeps the exact old scorer. Sorting score positions for the merge did not rescue it. A strictly greater score-one bound independently avoids walking a long excluded suffix when enough better bases are already known. A focused small-history rerun measured 3.03 to 3.10 µs at 17 versions with unchanged allocation; explicitly bypassing the empty indexed map gave 3.23 µs and was not retained. An append-witness variant removes repeated validation but isn't selected because its append-path cost and state have not earned adoption.

Qualification: 2,484 queries and 1,522,034 emitted positions matched the independent score oracle (including full-sort and nil controls), with malformed ordering and eligibility boundaries. Three minimal counterexamples reject weakened tie, membership, and uniqueness conditions. Two native 518-version histories were built by PUT, snapshot publication, reopen, and indexed planning on Lua and nginx contents. All eight plan receipts matched MA48 with/without the index at k=2/8. The separate real index tie/failure test checks actual score contributions and fallback. Existing index scope/alias/prior-generation and group lifecycle, focused race, and standalone build passed.

The table isolates candidate ranking in memory. Native cases establish plan equivalence, not end-to-end throughput or storage gains. Before promoting, measure how often real retained histories are long and sparse enough to qualify, and rerun on an independent host.
"""
Path("README.md").write_text(hdr+"\n".join(lines)+foot)
