# MA220: Fold repeated verified bundle rows in the reader

**EFFECTIVE with a conservative guard.** Reuse MA171's exact, bounded
inventory collector after each manifest has passed verification,
including base manifests consulted by changes-only deltas. Keep
occurrence totals independent of sorted unique digests and verify
exact declared counts, lengths, ordering, payloads and footer as before.

| Archive-copy verification | Occurrences / unique | Full heap | Changes-only heap |
|---|---:|---:|---:|
| Seeded independent objects | 32,259 / 255 | 14.04 → 8.34 MB | 39.42 → 33.72 MB |
| Executable excerpts | 22,018 / 93 | 9.70 → 6.46 MB | 24.61 → 21.64 MB |

Native 360 full, old-delta and changes-only parsed runs over aligned
fixture pairs; all exposed verification stats and planned counts matched.
The older emitter/verification paths, content proof and publication
order are unchanged. Neither percentage nor timing generalizes to
unique inventories or to file-system throughput.

**Counterexamples constrained the default.** Unrestricted fold raised
heap 7.60 → 8.25 MB when a repetitive prefix was followed by 14,336
unique rows. A first gate at 8,192 declared distinct rows avoided
that cost but still initiated an expensive probe for a 4,096-distinct
late-repeat fixture. The selected gate allows a probe only when the
declared distinct count is at most half the 4,096-row probe width.
A wrong header can choose a bounded path, never relax a count proof.
Later manifest/ref failures retain precedence over deferred repeated
length contradictions; when several lengths conflict, wording/order in
that diagnostic may depend on encounter order.

432 direct ordered inventory proofs covered probe and fallback edges.
Native parser/collision/refusal, crash, changes-only and DF45 producer
qualification retained with the exact candidate.

In the final native 16,384-occurrence panel, the 2,048-distinct boundary
case used 7.60 → 5.57 MB verified heap, while late-repeat used 6.91 →
6.92 MB. The 14,336-distinct counterexample returned to 7.60 MB.
Exact selected SHA-256: 989b2782a7a83541b3048a59e4647fad0b53bdd02da431b7fd315fbc404edb7d.
Eleven focused top-level race tests with native parser/crash subtests,
standalone Go build, file vet and zero-fuzz comparison all passed.
