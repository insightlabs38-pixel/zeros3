# MA42: Git pack ingestion, resolution and exact replay

**Verdict: EFFECTIVE within native Git paths.** Closed DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`, lines 76813–78349. [Method](METHOD.md) · [Reproduce](REPRODUCE.md) · [Next research](NEXT.md).

| Work measured | Stock → candidate | Finding |
|---|---:|---|
| ReadAt calls parsing a 2,048-entry, 372 KB pack | 4,110 → 142; 8.85 → 0.75 MB fetched | Keep the existing forward window and reuse covered entry headers. Parser still makes its whole-pack authentication pass. |
| Tiny-pack parse allocation | 84.04 → 0.80 MB/op | Retain flate state and copy scratch within one pooled reader. In three ordered pairs, the composed ingest screen's median time ratio was 0.137; not a signed service claim. |
| Larger independent full-entry resolve | 6.98 MB → 30 KB/op, atop the ingest improvements | Stream verified leaf payload into the object hash rather than retaining bytes that cannot be a base. |
| Authentic ZeroS3 history resolve | 102.8 → 71.7 MB/op, atop ingest improvements | Stream terminal delta spans when no uncertain REF parentage remains. Intermediate parent payloads remain materialized. |
| Authentic ZeroS3 history replay | 2.69 → 1.35 MB/op | Use each recipe row's exact metadata and write a single verified component directly. No credible timing gain for this authentic replay cell. |
| Tiny Git index parser | 58 KB file, 109 KB received in six reads | Existing multi-pass validation worth tracking but not changed. No evidence it dominates these pack workloads. |

**Selected composition control.** The separate final A/B reconfirmed 84.04→0.80 MB/op on tiny-pack parse. Authentic native pack parse allocated 1.11→0.15 MB/op, Resolve 103.61→71.65 MB/op, and replay 2.69→1.35 MB/op. These are separately measured stage allocations, not sums or end-to-end performance.

**Retention trade-off.** In a twelve-reader burst, the pooled buffers retained roughly 0.88 MB more heap after the first forced GC; after a second, both lanes were comparable. Data-source references were cleared on return. This is a process observation, not a hard heap bound.

**Exactness and compatibility.** Git generated and independently verified five pack/index pairs. Exact bytes, per-entry CRC, offsets and resolved IDs matched across the seven first-stage lanes, additional header reuse and leaf controls. The composed patch keeps the original digest-only helper for existing callers. First full compile exposed that compatibility need; no regression tests were changed. The final composition passed native pack and idx compatibility controls, deep checks before and after compaction, malformed fallback and recipe regressions, targeted race, standalone build, and 48 signed operations with two clients over SHA-256 and authentic history Git packs.

**What this does not establish:** storage savings, real device read counts, production p95, or improvement on non-Git workloads. Index-pass fusion would require preserving checksum/validation error ordering. Adoption should rerun integration against the then-current development head.
