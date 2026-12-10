# F27 architectural consolidation audit

Engine: research/next `097a411a` (zeros3.go `971ed414`, 147,990 lines). Host: 4 vCPU, 15 GiB, ext4 on virtio (no device
flushes, no PMU). Toolchain go1.27.5. Verdict and qualification status: see STATE.md.

## Findings
1. **Almost everything is reachable; very little is exercised.** A type-checked reachability pass (code/inv) finds 110,496
   of 113,896 function lines (97%) reachable from `main`, because the CLI dispatches every subsystem. Statement coverage
   of a real S3 + CLI workload (code/probe) is 13.0% default, 21.7% with optimize/authority/txn, 11.9% on the legacy
   formats. The representation stack (store levels 6-12, about 62k lines, 1.79 MB of the 4.48 MB main-package text) runs
   0-2% of its statements by default. Per perf-book 11-9, that code costs binary size, build time and qualification
   time, not hot-path CPU: the functions the default workload ran total 998 KB of text. No PMU, so front-end cost is not
   measured.
2. **Dead code is small and old.** 45 functions (730 lines) and 7 types are reachable from neither `main` nor any test
   (raw/inventory/dead.tsv), e.g. `repIRMaterializeRange` (flagged by F12-006 at DF27), `ncNumcoreObject.DecodeTo` and
   the whole `dwDcoreSelect` estimator path. 169 more functions (2,670 lines) are reached only by tests. Two dead functions
   (`dwDcoreEnvelopeSize`, `dwDcoreProgram`) sit inside the plan-cache producer closure of kinds O and P (the closure counts every
   function that takes `&dwDcore_flatePool` as a mutator of state O/P read, reachable or not), so deleting them would change those
   producer digests and drop every cached O/P plan on upgrade; P1 keeps them.
3. **Publication has four writer regimes, and only one is qualified.** split (default), txn (DF56 units), J2 grouped
   journal and loose (no segments) are chosen by environment variables per process. On 390 regression tests
   (raw/lanes): split 0 failures; txn 11; J2 16 plus a hang; loose 48 plus a hang. Most are tests that assume the
   default layout. Three are not:
   - `ZEROS3_PUBLICATION=txn` is silently ignored on a J2 store or with segments off (zeros3.go:20342). DF56's own
     tests then wait for units that never come (the two hangs). P2 reports it at open.
   - Under txn, read-only tools against a live writer fail: `OpenStoreShared` refuses as degraded whenever a unit is
     between its segment write and its frame write (TestP3_ReadOnlyTools..., TestP1C_SharedOpener...). DF56 recorded
     this cost only after a crash (IDEAS D56-V); here it happens in normal operation. Measured (raw/ro-live-shared-open.txt,
     3 runs of 5 s, 3 KB PUTs, a shared open every 20 ms): txn refused 2 of 297 opens, split 0 of 511.
   - Under txn, a failed segment fsync fails every later batch until reopen (TestP1C_FailedBatchFailsEveryMemberAndOnlyThem),
     a wider failure scope than split (documented by DF56 as intended).
   J2 also lacks fail-closed coverage: the unknown-record and torn-frame tests hand-craft J1 frames, so they test
   nothing on J2. Probing it found a defect: J2 cuts off a sealed group that holds an unknown record type as if it were
   a torn tail (`journalCheckGroup` folds the type check into the frame checks, zeros3.go:18077), so an older build
   opening a newer build's J2 journal discards the newest records; J1 refuses the same record. P4 fixes it.
4. **Pareto at the pin (measured, raw/ab, rules frozen in raw/ab-prereg.md before the runs).** Medians of 3, ratio to
   split. Device bytes and writes per op include the syncfs drain.

   | cohort | txn bytes / writes / p50 | j2 bytes / writes / p50 | loose bytes / writes / p50 | footprint txn / j2 / loose |
   |---|---|---|---|---|
   | c1 1200 Go source files, conc 1 | 0.72 / 0.57 / 0.84 | 1.01 / 1.02 / 1.00 | 2.32 / 3.10 / 2.36 | 1.032 / 1.033 / 0.986 |
   | c16 same, conc 16 | 0.79 / 0.32 / 0.86 | 1.04 / 1.08 / 1.01 | 3.99 / 10.1 / 3.74 | 1.017 / 1.024 / 0.986 |
   | v4 150 keys x 4 versions, 4 KiB | 0.60 / 0.46 / 0.86 | 1.04 / 1.02 / 1.07 | 2.88 / 3.37 / 3.79 | 1.070 / 1.107 / 0.993 |
   | big 20 x 2 MiB | 1.00 / 0.86 / 1.03 | 1.00 / 0.99 / 1.01 | 1.00 / 1.14 / 0.99 | 1.000 / 1.000 / 1.000 |

   - T1 (txn bytes <= 0.85x split on c1, c16) PASS: 0.719, 0.792. This replicates DF56 at the pin.
   - txn is a distinct regime: cheaper writes, but the store is 1.7-7.0% larger after the run. On c1, 308 KB of it
     (257 B per object) are units left in packs as dead records. Follow-up (raw/maint, rule M1 frozen in
     raw/maint-prereg.md): default `gc -apply` then `repack -apply` reclaim none of it (c1 1.0325x, v4 1.074x after),
     because the pack stays far above the 50% live threshold. Post hoc, a full rewrite (`repack -recompress
     -max-live-percent 100`) brings txn within 0.03% of split, and both verify. So the cost is permanent under defaults.
   - The same follow-up shows deferred compression never happens by default: ingest writes raw records ("repack
     compresses later", zeros3.go:2076), but default repack skips fully live packs. `-recompress` shrinks c1 from
     12.0 to 3.06 MB (3.9x) and v4 from 2.81 to 1.23 MB, a larger footprint lever than any mode choice (IDEAS R11).
   - loose is dominated by split under rule D1 (2.3-4.0x device bytes, 2.4-3.8x p50 on small objects). It is 0.7-1.4%
     smaller on disk, which D1 did not cover.
   - J2 is not dominated under the frozen rule, only because on the 2 MiB control it is 0.02% lower on bytes and 0.9%
     lower on writes, inside the run-to-run range. On every small-object cohort it is equal or worse on all three
     metrics, writes 2.7-3.5x the journal bytes per object and is 2.4-10.7% larger. D1 had no noise margin; that
     was a mistake in the rule, reported rather than changed. J2 is also the only format with a verifiable journal
     cursor (`readJournalCursor`), so it is a capability, not only a cost regime.
5. **The same root identity is encoded three ways.** The compact journal root (DF40, `appendJournalBinRoot`) and the
   namespace checkpoint share `nsParseUUID`/`nsParseETag`: raw UUID, raw MD5, version elided when equal to the UUID.
   ZMF2 manifests store the same fields as text. Measured with the engine's own encoders (code/identity_bytes_test.go.txt):
   a one-chunk manifest is 282 B, of which UUID 36, VersionID 36 (equal to the UUID for every ordinary PUT), ETag 32,
   CreatedAt 30; the journal root for the same object is 92 B. Modeled saving from reusing the journal primitives
   in the manifest: about 94 B per object, 0.9% of the c1 footprint (F25B measured ZMF3 at -1.0 to -6.3% physical).
6. **Two pieces of accounting are kept twice and disagree.** Open-segment bytes live in the writer's counters, so
   `zeros3 stats` on a stopped store reported an open segment as 0 bytes while subtracting its inline manifests:
   `chunk_store_file_bytes` -5,949 and `actual_store_file_bytes` 3,043 for a 101 KB store. Both the owner and
   read-only paths also counted an open segment as a 0-byte pack (`packed_stored_bytes` -80). The usage builders
   `packUsagesForState` and `usagesFromCounts` are two copies of one construction. P3 fixes the accounting.
7. **Settings residue.** 50 `ZEROS3_*` variables (raw/settings.tsv): 8 independent cache budgets with no global
   memory budget, 2 ablation switches kept as measurement instruments (`INGEST_ABLATE`, `PUB_ABLATE`; DF20/DF59/DF60
   harnesses use them), and 6 knobs that no test or harness sets (`CAS_BATCH_MIB`, `CAS_SYNC_WORKERS`,
   `NS_PAGE_CACHE_MIB`, `REMOTE_CACHE_MIB`, `REMOTE_DISK_CACHE_MIB`, `SERVING_PURGE`). 15 CLI flags are labelled
   "research" in their help text, e.g. `serve -binary-manifests`, which new stores already get by default. Writer mode
   is per process while the txn fence is per store, so a fenced store can be written in split mode.

## Patches (patches/, each applies alone to 097a411a with `git apply`; source map and producer table regenerated)
- **P1 dead code**: deletes 43 functions and 7 types (-907/+52 lines incl. the regenerated map). Producer digests
  unchanged; only `rgProducerSource` (the whole-file digest) moves. No behavior change.
- **P2 txn-inapplicable report**: an open that asks for units on a J2 or loose store logs why and stays split.
  Test TestF27TxnRequestOnInapplicableStoreIsReported fails on the pin, passes patched, under all four mode envs.
- **P3 stats open-segment accounting**: read-only openers keep their own scanned open-segment bytes and records;
  open segments leave the pack summary. Test TestF27StatsOpenSegmentReadOnlyAgreesWithOwner fails on the pin, passes patched.
  Public JSON changes value, not shape: `pack_count` no longer counts open segments.
- **P4 J2 sealed unknown-type group fails closed**: a group whose footer digest verifies but which holds an unknown
  record type stops the open with `unknown-record-type` damage; a torn copy of the same group still opens. Test
  TestF27J2SealedUnknownRecordTypeFailsClosed fails on the pin (journal 426 -> 260 bytes), passes patched. This is a
  behavior change (refuse instead of truncate) and needs the compatibility decision the brief reserves.
- **P5 one pack-usage builder**: `packUsagesForState` becomes `usagesFromCounts(st, usageCountsFull(st, live))`, removing
  the second copy (-35 lines of logic). Same output by construction (open packs' counts are ignored in both); the DF49
  incremental-vs-full check now compares two count paths through one builder. On top of P3, take P5's version of that
  function. Pack, usage (DF49 verify on), repack and stats tests pass.
Applied together they need the source map (`testing-harnesses/z4/c1/srcmap.py zeros3.go`) and producer table
(`ZEROS3_PRODUCER_UPDATE=1 go test -run TestDF45ProducerIdentity`) regenerated once. Producer sums do not move in any
of the five; only the whole-file digest does.

## Qualification (raw/qual)
validate.sh fast passed on P1, P2 and P3 each and on P1+P2+P3 together. root-qualify (full, strict) on P1+P2+P3:
2144 pass, 259 skip, 0 test failures; it exits 1 on one unexpected skip, TestDF65Phases, because the pin's
skip-policy.tsv has no DF65 entry (pin debt, untouched by the patches). P4 qualification: see STATE.md.
Authority and authority-race lanes were not run.

## Reproduce
`code/inv` (inventory: `go build`, `f27inv -dir ENGINE > inv.tsv`), `code/probe/workload.sh`, `code/lanes/run.sh`,
`code/ab/ab.sh OUT SCRATCH` then `code/ab/ab_eval.py OUT/put.jsonl OUT/foot.jsonl` (iobench: F22 code on audit/df-f7-f14).
