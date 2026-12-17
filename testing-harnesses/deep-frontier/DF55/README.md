# DF55 · I/O convergence and correctness

**Verdict: DF55_PARTIAL.** DF55 closes the F24-001 class of data-loss defects in S3 request dispatch, makes verify -deep prove remote packs independently of the cache, fixes five F24 operability defects, and fixes a data race that the race lane found. Remote scans now use bounded windows: on a real signed endpoint at 80 ms / 100 Mbit, recall and local restore are 14–17x faster.
The final engine passed every frozen rule of the fresh confirmation h55b except one. With no network shaping, verify -deep ran 1.256x slower than DF54 (limit 1.15). That is the cost of streaming every offloaded pack whole to prove it.
The first frozen candidate also failed its verify -deep rules on h55. Both failures are recorded as measured.
Source: DF54 close `cab7cb4d`, engine `dd7524ab`. Audit evidence F22–F24 was read only (`audit/df-f7-f14` @ `50ec6ae2`).
Final engine `zeros3.go` `7d13ee64…`. It is the h55b engine `29211977…` plus D55-S (the staging-window wait), a regenerated producer table and source-map digits. R8 rechecked it at 80 ms: recall 0.056, restore 0.060, verify -deep 0.170, all exact.
See [LEDGER.md](LEDGER.md) for pins, claims, frozen rules, commands and identities, and [IDEAS.md](IDEAS.md) for next experiments.

## Correctness (each reproduced on DF54 first, through real signed requests)
- **D55-V: F24-001 (HIGH) and the rest of its class.** boto3 1.35.36 against DF54 showed (raw/dispatch):
  - `DeleteObject(VersionId=<old>)` deleted the current object, and keep-versions-0 passes made the loss permanent.
  - `Get/HeadObject(VersionId)` served the current bytes.
  - `PutObjectTagging` replaced the object's bytes with the XML document, and `PutObjectAcl` replaced them with 0 bytes.
  - `DeleteObjectTagging` deleted the object, `DeleteBucketCors` deleted an empty bucket, and `PutBucketVersioning` returned OK.

  `refuseUnsupportedQuery` now runs before any read or change:
  - a malformed query, or a `versionId` that is empty, repeated or not `null`, gets 400 InvalidArgument;
  - an unimplemented subresource (11 object, 25 bucket), or `partNumber` without `uploadId`, gets 501.

  `versionId=null` still names the current object. This is a refusal, not support for S3 Versioning.
- **D55-D (new).** verify -deep checked offloaded chunks against the remote page and disk caches. With a warm cache it reported 4 of 6 damaged remote records; the cold control found all 6.
  - Fix: each offloaded pack is now streamed once from the remote object through `verifyPackFile`. A pack that fails has its cached pages dropped, so its chunks are re-read and reported.
  - Tests cover a warm restart, a cold store and a warm process (mutants 14/15 killed; M15 is equivalent).
- **D55-S (pre-existing, found by the race lane).** A panic during staging left a parallel staging window still running while the deferred restores executed. This race explains part of a Go heap-fault flake: 15/160 before the fix, 4/120 after. The residual cause is open (IDEAS Q55-1).
- **F24 operability.**
  - 004: offline gc and repack now exit non-zero after a failed seal.
  - 005: hitting the descriptor limit (16 descriptors, real server) returns 503 SlowDown instead of "manifest corrupt".
  - 006: a retried backup release is recognised and leaves the registry unchanged.
  - 008: abandoned pack staging files are removed at owner open.
  - 003 (32 MiB tmpfs, free-space floor 0): DF54 managed 69 of 507 deletes and stuck at 0 B free. A 2 MiB ballast lets DF55 complete 475 of 475 deletes and reclaim the space.

## Data movement
- **D55-R** builds on F23-P1, rebased onto pack format 2. Each scan uses at most two 4 MiB windows, under a 64 MiB process budget; when the budget is spent, reads go direct. Windows are cancelled and awaited on seek and Close, and their buffers are pooled.
- **D55-D2.** The verified stream also seeds the memory and disk page caches, which replaces F23-P2.
- **D55-F.** Manifest reads on the serving path borrow descriptors from the FD cache. Opens for 400 small GETs fell from 437 to 42; latency did not change measurably.
- **Cost map** (DF54, raw/costmap): a 1 KiB PUT writes 19.7 KB to the device, and a 4 KiB range read moves 30x its size to check the whole chunk's digest. Both are left for DF56+. A 4 MB PUT reads its payload back once; that is the publication gate's check and is kept.

## Confirmation (real serve backend, netproxy shaping, independent loadgen and DF54 verify -deep on every lane; medians of 3)
| rule (frozen before each set) | h55: frozen CAND `56f2f272` | h55b: final engine |
|---|---|---|
| R1: every read back exact; incumbent verify -deep clean | PASS (72 receipts) | PASS (72) |
| R2 at 80 ms: recall ≤0.20, restore -mode local ≤0.25 | 15.0/228.6 s = **0.066**; 0.071 | 4.87/85.3 s = **0.057**; 0.060 |
| R3 at 80 ms: verify -deep ≤0.50 | **FAIL** 0.974 (76.1/78.1 s) | PASS **0.170** (4.02/23.66 s) |
| R4 at 80 ms: tier move ≤0.90, scrub ≤0.90 | 0.742; 0.738 | 0.702; 0.701 |
| R5 unshaped: every lane ≤1.15 | PASS (0.74–1.05); jitter lane: verify -deep **FAIL** 1.463 | **FAIL** verify -deep 1.256; other lanes 0.57–1.01 |
| R6 at 80 ms GETs: recall ≤0.05x, verify -deep ≤0.10x | 24/2606; **FAIL** 1280/3045 | 9/980; 14/783 |
| R7 peak RSS ≤ incumbent + 64 MiB | PASS (worst +55.2 MiB) | PASS (worst +41.9 MiB) |

- **Why h55 failed verify -deep.** h55 offloads 82 MB, more than the 64 MiB memory cache, so seeded pages were evicted. Revision D2 also seeds the disk cache.
- **Limit of h55b.** h55b offloads only 31 MB, so it does not exercise eviction.
- **Development rerun (not confirmation).** On the h55 store, verify -deep took 11.7 s with 36 GETs at 80 ms (DF54 78.1 s), and 7.9 s with jitter (DF54 47.4 s).
- **Cause of the unshaped regression.** It comes from streaming whole packs: the build without D2 was just as slow (raw/h55b/diag.log).

## Qualification (final engine 7d13ee64; test binary 6f11e545; production binary 09168c9f, reproducible)
- **fast:** PASS.
- **Strict root-qualify:** PASS, 2343 = 2095 pass + 248 policy skip. That is +21 DF55 tests, none removed, no status change; costs and baseline refreshed.
  - One exact prior-failure acknowledgement: TestP3_RepackCrashPointsWithPipelinedStaging, a runtime heap fault (raw/flakes).
- **Authority:** PASS, hook lane 1986 + 237, native lane 109 + 11.
  - Two acknowledgements, each backed by this batch's own runs under the hook at 4-way load:
    - FB03: DF54 6/20, DF55 8/20.
    - DF46ColdCarryRefusesDamage: 1/20 on both.
  - Three payload-damage tests were classified `corruption`, with a new G1 rule.
  - G1 ledger: exit 0, 319 tests, 36 invariants.
- **Targeted race:** 48 of 48 pass, 0 DATA RACE.
- **Fuzz:** `FuzzDF55QueryRefusal`, 45 s, 369,830 execs: PASS.
- **Static:** gofmt, vet, standard library only, no new imports, reproducible build, source maps, identity (31 commits, no trailers).
- **Earlier attempts:** failed runs on earlier binaries are kept, each with its cause:
  - qual-attempt1: stale producer table;
  - authority-attempt1: heap fault;
  - race-attempt1: the D55-S race;
  - attempt3 run1 of qual and authority.
- **Not run:**
  - real power loss and ENOSPC kill-cut lanes (F24 d4 on the ballast);
  - an old-reader compatibility lane (no format change);
  - the 1 Gbit lane;
  - a real cloud provider;
  - MinIO;
  - F23-P3.
