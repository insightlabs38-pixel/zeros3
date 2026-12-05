# MA58: Exact graph construction and bounded candidate ranking

**Verdict: EFFECTIVE.** Closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43, lines 90,393–91,192. Reviewed graph construction and external refs, retained option/blob layout, and exact sketch/index shortlists. The selected patch compacts the history tracker, removes a duplicate digest-membership set, and keeps the bounded exact shortlist. All future candidate order, eligibility and forced-root behavior are unchanged.

## Matched measurements

Final five matched cases, stock → selected:

| Workload | Median time | Allocated/op |
| --- | ---: | ---: |
| 47 tied sketch candidates | 5.26 → 1.87 µs | 2,000 → 16 B |
| 2,048 tied sketch candidates | 435 → 71 µs | 120,237 → 49 B |
| 32,768 tied sketch candidates | 12.00 → 1.57 ms | 2.76 MB → 12.6 kB |
| 32,768 mixed-score sketch candidates | 11.32 → 1.68 ms | 2.75 MB → 14.1 kB |
| Native full non-alias-heavy builder | 516 → 567 ms | 39.68 → 39.57 MB |
| Native builder, 8,192 alias-heavy keys | 125 → 86 ms | 17.67 → 15.14 MB |

The native builder timings varied substantially; the repeatable builder result is lower allocation on the alias-heavy cohort, not a general speedup. The shortlist case has a repeatable, independent bounded-top-K benefit. Comparator-only did not help. Sketch/optional index ranking is not the full optimizer; native plan results verify equivalence, not end-to-end speedup.

A [separate compact-external-root patch](patches/outside.patch) reduced scoped alias-heavy builder allocation from 21.32 to 15.36 MB. The same mode had noisy elapsed time and negligible benefit in an unscoped build, so it is not selected. Per-root component IDs also preserved deduplication but did not materially change the current fixture.

## Separate writer contract fix
[rgBlob now returns its original write length](patches/blobwrite.patch). Stock kept the correct contents and piece ends, but returned zero for nonempty writes, so standard io.Copy reported a false short write. The fix preserves every byte and alignment boundary, including multi-piece writes. Existing windowed encoder/recode callers ignore the count, so no current production corruption is claimed. Extracted contract tests and the standalone source build passed.

## Reuse and scope
The [selected patch](patches/selected.patch) and [tested composition](patches/composed.patch) leave the on-disk format unchanged. Independent receipts cover 784 exact ordered rankings, four genuine graph scopes, real indexed lookup/fallback and the compiled optimizer's scoped/whole-store plans. See [methods](METHOD.md), [reproduction](REPRODUCE.md), and [handoff](NEXT.md). Native archival body construction stayed within generated scratch stores; no audit artifacts were placed on protected branches.

The independent [bounded envelope-capacity hint](patches/blob.patch) assembled the exact same 2 MiB multi-piece CAS data with 12.81 → 4.30 MB allocated per operation (3.02 → 2.27 ms median in its isolated lane). Invalid, zero, or oversized hints never become authority over CAS bytes; the missing-piece test still returned no partial envelope. This patch is not part of the selected ranking/builder bundle.
