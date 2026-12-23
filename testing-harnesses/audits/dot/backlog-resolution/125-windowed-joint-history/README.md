# DF138-I3: windowed joint edit blocks for >32 MiB contents
Independent unmodified DF139 8c8941471b643db3f833a6246fb3f0795041c396 / engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. The existing native joint-history planner omits large contents. This pass compares actual native windowed delta envelopes and bounded existing ZH1 blocks for a controlled history over the genuine 41,980,965-byte CLDR/CRD concatenation assembled in unit084. Twelve cumulative fixed-size replacement epochs, eleven original windows each, with deterministic 1KiB-or-smaller replacement bytes drawn from pinned actual historical Go source. This is a controlled edit workload on authentic content, **not** an observed historical release or database write trace.

Native WDX baseline: one reusable real native windowed index on the complete root, production auth window geometry, coded segmented envelopes, exact whole decoder SHA and 16 deterministic selected 4KiB ranges per version. Candidate: immutable 4MiB windows over same base, per-window native matcher and existing jhEncode/jhOpen, 32KiB native composed frames executed with authExecState, full window and original whole-version SHA checks, explicit serialized full-root/window-block/member-digest directory. Independent exact ranges include four cross-window boundaries per version. The second diagnostic additionally tests twelve independently encoded star members per window and one pooled star with the exact same native ZH1 geometry. Whole SHA proof for every member in all three variants.

| Actual encoded bytes | Bytes |
|---|---:|
| Existing full-object coded WDX single-root envelopes | 1,740,120 |
| Independent single-member windowed ZH1 (members not pooled) | 363,892 |
| Pooled star windowed ZH1 | 57,185 |
| Chronological joint tree windowed ZH1 | 56,801 |
| Prototype shared directory | 5,007 |

The prototype joint tree + directory totals 61,808 bytes, but the critical distinction is **pooling independently coded columns and windowing**, not a deep edit path: pooled star is just 384 bytes larger than the joint tree (0.67% of tree payload), with simpler base matching. The two runs produce identical block bytes and exact whole/range proofs; raw receipts and all native hashes preserved. Root bytes shared and excluded from both arms. These are encoded envelope + prototype directory totals, not filesystem or native full-store space. Existing WDX framing includes its own independent frame witnesses and full native lifecycle; the prototype has whole/window witnesses and exact test proof but not equivalently qualified publication/serving semantics yet.

Primary run native index+encode CPU ~2.07s, whole proofs 1.50s; windowed joint encode ~1.98s, whole proofs 1.56s. Diagnostic run adds comparison star matching/verification so its encode timing is not a clean tree comparison. Native WDX DecodeRange and direct prototype frame execution have different range geometries (public native server path can decode narrower segments); do not claim 40x native latency based on these differences.

Resolution: compelling larger-history representation candidate, but prefer test of simpler pooled-star design and native exact content/manifest/GC boundaries first. Need a real large shifting/variable-length history, representation identity/recovery/lifecycle, calibrated native serving and proof cost; no changes to current 32MiB planner bound. Preserve both exact variants and negative insight about tree complexity. No cumulative work.
