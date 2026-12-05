from pathlib import Path
import csv
def rows(f):return {(r["case"],r["mode"]):r for r in csv.DictReader(Path("raw/"+f+".tsv").open(),delimiter="\t")}
order,native,census=map(rows,["order-summary","native-summary","census-summary"])
def cell(d,c,m,k):return float(d[c,m][k])
def mb(d,c,m):return f"{cell(d,c,m,'B/op')/1e6:.2f}"
def ms(d,c,m):return f"{cell(d,c,m,'median_ns')/1e6:.2f}"
c="Order/N65536/mixed"
s=f"""# MA50 exact authority maintenance
**EFFECTIVE for temporary allocations and exact ordering.** All physical storage receipts, revert behavior, and native rebase decisions remain unchanged. Selected components: streaming retire order, private reconstruction buffer, typed accounting, and bounded private rebase census.

| Isolated lane | Result |
|---|---|
| 65,536 mixed-depth bodies | {mb(order,c,'stock')} MB → 0 allocated, {ms(order,c,'stock')} → {ms(order,c,'stream')} ms for order only |
| Alternate stable buckets | {ms(order,c,'bucket')} ms with {mb(order,c,'bucket')} MB scratch at the same scale; not selected |
| Authentic CDC reconstruction | {mb(native,'Materialize/Authentictrue','stock')} → {mb(native,'Materialize/Authentictrue','combined')} MB/op; all 37 missing chunks restored in each native backend |
| Grouped physical accounting | {int(cell(native,'Storage/Groupedtrue','stock','allocs/op')):,} → {int(cell(native,'Storage/Groupedtrue','combined','allocs/op')):,} allocations; timing did not consistently improve |
| Rebase census, 512 records × 24 source-derived refs | {mb(census,'Census/W24','stock')} MB → {cell(census,'Census/W24','rebase','B/op')/1e3:.2f} KB/op; isolated census, not end-to-end rebase |

Qualification: 175 independent order/error-cursor cases emitted 1,009,632 matched positions. Native authentic and synthetic histories in both loose and grouped layouts matched physical metrics and actual retirement order. Independent raw chunk and whole object SHA checks, full native rebase dry/apply receipts on a shared persisted physical fixture, reopen/resolved retained history, protected/incomplete-root and representation paths, focused race and standalone build all passed. The 1 MiB CAS batch control matched as well; the optional external eight-revision X9 replay was not run because its archived fixture was unavailable.

A stock-vs-stock negative control showed separate grouped store rebuilds can differ by a few bytes of touched pack size. The final comparison preserves all receipt fields and clones the same closed layout instead.

These changes do not save on-disk bytes or change admission, geometry, expiry, resource policy, or retirement proofs. The large order result is the ordering step before physical I/O, not complete revert latency. Ext4 and single-host timing results are preserved rather than extrapolated.
"""
Path("README.md").write_text(s)
