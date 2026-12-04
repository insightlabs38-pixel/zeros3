# MA28: smaller exact readers, scratch and reimport

**EFFECTIVE: portable verification and matching reimport allocate less.** Reviewed all native bundle/import and adjacent delta code in qualified DF33 lines 54427–56368. No change to native format, footer or record checks, base authority, decoder semantics, durable order, or import publication. The existing manifest comparison in the new reimport path is exact bytes read to EOF, not another hash of both copies.

| Area | Paired evidence and decision |
|---|---|
| 128 KiB reader and lazy payload/decode scratch | Initial combined native reader: −90.8% B on a tiny bundle, −77.5% on a 257-object catalog, −43.9% on an all-base changes delta. Lazy scratch was stronger than the eager maximum on the compressed study. |
| Per-record messages and manifest byte reuse | Independent native verification of the 120 MB bundle: −19.9% B. Format text only after a failed read; compare the expected UUID without an ordinary new string; reuse manifest bytes only while they're borrowed. The selected scratch retains at most 1 MiB between manifests. |
| Matching import identity with a fixed 32 KiB buffer | Reimport receives already verified bytes and compares the existing file exactly. The whole-file comparison stack saved 9.3% B on the 120 MB import, while the streamed approach saved 18.3% B without buffering the whole existing file. Every existing file read is still checked for errors. |
| Clear and reuse the parsed chunk slice | Exact and −15.6% B on the wide reader. The isolated catalog/shared tests were 8–17% slower, despite smaller allocation counts. Preserved as a separate experiment, not selected. |
| Hoist existing DEFLATE work tables | No material compressed allocation improvement; paired compressed shared time was ~5.8% slower. The engine already pools the work tables, so its implementation stays. |

These are warm local process allocations, not RSS or persisted bytes. Native A/B output proved 11 verification receipts and two import receipts identical, including callback bytes, stats, fragmented input, local delta base references and exact resulting descriptor. Importers keep the borrowed descriptor copy, staged data is committed in the same order, and full CAS content checks stay in place.

See [review map](REVIEW.tsv), [reproduction](REPRODUCE.md), [paired decomposition](raw/decomposed-paired.tsv), [reimport evidence](raw/reimport-paired.tsv), and [the runtime stack](patches/selected.stack.patch).

**Final five-pair confirmation.** Tiny verification allocated 90.7% less; catalog verification 77.4% less and was 26% faster by the paired median. Wide verification used 20.6% less allocation with essentially unchanged median time (+0.2%). Wide reimport went from 236.1 to 192.9 MB allocated and was 19.5% faster by paired median; these are exact comparisons on one fixed wide store, not production throughput claims.

The exact selected stack passed 17 focused, seven race-enabled and seven cumulative top-level tests with MA27, plus the single-file stdlib build. The full suite was not run. All 13 focused exact receipts also match when applying both MA27 and MA28.
