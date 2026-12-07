# MA512: compact lookup allocation benefit replicates on PyArrow; defer adoption
**Preserve exact MA509 patch; not selected.** Four independently produced native Gisette cases, 13,824 exact physical 4 KiB samples, matching roots, recipe identities and input digests in all six mirrored passes; two actual sources and one baseline alias. Normal GC and no-GC are separate.

| Ordinary case | Canonical → ordinal allocated B/op | Ordinal CPU pair deltas | Same-binary alias CPU |
|---|---:|---:|---:|
| 1,024 plain V2 | 2,389,164 → 2,274,776 | −1.7%, −19.2% | +5.1%, −22.6% |
| 1,024 Snappy V2 | 2,708,556 → 2,611,876 | −8.7%, −5.6% | +8.4%, +14.5% |
| 256 Snappy V2 | 1,027,262 → 1,027,262 | −3.2%, +30.9% | +14.6%, +6.2% |
| 64 plain V2 | 445,296 → 445,296 | −9.1%, −13.6% | +6.9%, −25.0% |

Allocation improvements are real for qualified wide tables and replicate across writers. CPU evidence is encouraging for the wide Snappy cell but plain is within placebo and the 256 control has an unresolved pair. The temporary exact table costs implementation complexity and is not worth default promotion until a measured RAM-bound use case clears that uncertainty. No other change to the canonical source. [Raw values](raw) · [Recompute](code/summarize.py).
