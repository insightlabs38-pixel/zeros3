# MA79: choose genuine numeric bases and reuse exact sizing

**Verdict: EFFECTIVE.** Closed DF40
`71441eebdf2d614abc7c912fd19a150460d65c1b`, lines 114298–114777.
Retain [the selected patch](patches/selected.patch) and reproducible
experiments. There are no production file, feature-key, or wire changes
on the audit branch.

| Mechanism | Evidence |
|---|---|
| Match real geometry before ranking | Four valid same-name, wrong-shape versions displaced the correct numeric predecessor for a genuine OLMo tensor. Stock used its generic exact fallback at 94,892 B estimated target cost. The checked native candidate was 75,174 B. After both arms applied, GC/repack/compact, full store files were 896,695 → 877,251 B; allocated bytes 942,080 → 925,696. Signed GETs and deep verification passed. |
| Scope a memo entry to its native encoder inputs | Reusing a one-base price during the ordered two-base plan gave 75,426 B after pin pricing, vs 75,461 B on a fresh count. The scoped memo returned 75,461 B. Ordered base and aux IDs and codec options are part of its identity. |
| Reuse exact verified sizing bytes when small | A genuine native 74,630 B archive now encodes once rather than twice, with unchanged archive SHA. In four paired applied trials, median was 62.4 → 43.9 ms and allocator traffic 56.3 → 38.8 MB. Keep at most 1 MiB in fixed-size pages, only for applied source objects no larger than 1 MiB. The 1,250,627 B program still encodes twice, matches its stock SHA, and showed no meaningful timing benefit. An oversized capture releases pages; publication rechecks context per chunk and handles short writes. |
| Keep canonical names and top rank candidates cheaply | In 240 cross-format aliases, prepared ordinal lookups were 28.6 → 4.8 µs with zero per-operation allocations. Selecting top three from 16,384 pre-scored candidates was 3.92 ms → 55 µs; this does not include generating scores. The exact descending order and newer-index tie rule matched 512 panels. |

Eligibility preserves the existing native copy lane for exact typed
lengths and the proven source geometry for floating and quantized paths.
The experiment did not enable compact-factor prediction as normal policy:
LR47's benefit was specific to selected OLMo update structure. Existing
verification, reserve, retention and signed read behavior remain in
the normal applied flow. Price family and bitstream equality are distinct
from actual space recovered, which the applied fixture reports separately.

[Reproduction](REPRO.md) · [Follow-up](NEXT.md) ·
[Applied A/B](raw/selected.txt) · [Benchmarks](raw/medians.tsv)
