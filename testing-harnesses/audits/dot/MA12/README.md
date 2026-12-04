# MA12: ordered history, listing, and exact request preparation

**EFFECTIVE.** Read 21931–23920 on Q1 source `133703d6d8a8d7c6c6eccf4218b88877ae15ab36`. Five isolated performance patches. No changes to authorization, normalization rules, checksums, failure behavior, or emitted bytes. [Method](METHOD.md).

| Candidate | Matched native observation | Disposition |
|---|---|---|
| Skip copy/sort for strictly ascending history | 8,192 versions, keep-last-only: 220,280→49,152 B/op, 16→1 allocation, −79.7% paired median across five improvements. Reversed inputs preserve sort behavior; small reversed/cutoff timing mixed. | PATCH_READY on the common sorted path. |
| Keep the emitted owned list key as cursor | Save two allocations for plain pages and three for delimiter-folded pages (64–72 B/op). Timing inconclusive. | PROMISING_NEEDS_VALIDATION; do not attribute broad listing gains. |
| Format percent escapes with direct uppercase hex writes | Mixed reserved UTF-8 key −85.3% paired time and 280→96 B/op, six→one allocation. Short ASCII path fragment −63.0% (all five improved). | PATCH_READY, exact canonical bytes unchanged. |
| Write sorted query outputs into one pre-sized builder | Repeated query −8.1% paired, 287→253 allocations, small query wall inconclusive. Does not change sorting, exclusion, duplicate or empty entry output. | PATCH_READY, modest composition win. |
| Borrow an already normalized header value | MIME string 56→0 B/op, three→zero allocations, −86.3% paired. Mixed spaces/tabs continue using the original conversion. | PATCH_READY for the common-case transform. |

The five candidate builds and control ran the same focused native model tests. Verified independent retention reference including reversed ordering and slice ownership; exact list continuation across 48 delimiter groups and 48 plain keys; percent encoding via the existing rule with a separate implementation across all 256 byte values; canonical output and whitespace equivalence. Matched source bytes after clean diff application. Both an independent control build and the five-patch interaction build passed 26 affected tests: ordinary signed and presigned responses, URI and query fixtures, ListObjectsV2 and retention.

**Signed handler diagnostic:** Five paired in-process trials at 768 pre-signed requests per round produced -15.4% for bucket HEAD, -8.9% for escaped object HEAD and +0.5% for folded LIST. Every paired range crossed zero (worst upper bounds +145.1%, +81.0% and +36.4% respectively), so the signed-path timing is inconclusive; it does not establish an end-to-end improvement. Otherwise, the numbers above are component microbenchmarks, not end-to-end S3/network speedups. All measurements were local Linux/amd64 EPYC 9V74, Go 1.27.0, GOMAXPROCS=4. No full suite or external endpoint exercised.

[Code](code/) · [Exact diffs](patches/) · [Raw measurements](raw/summary.tsv). Reproduce isolated runs with `bash code/run.sh REPO /path/to/go FRESH_SCRATCH`. For interaction and handler timing, build control and the five candidates together via `bash code/integration.sh` then `bash code/signed-pair.sh`; [diagnostic method](code/SIGNED.md).
