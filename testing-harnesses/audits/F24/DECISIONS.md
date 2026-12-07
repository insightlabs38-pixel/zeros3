# F24 decisions

## Run decisions

| id | decision | reason |
|---|---|---|
| D01 | Baseline DF49 close a43758fb, not the active DF50 snapshot | latest closed and qualified engine at claim; one matched pin for every lane, the holdout and the mutants |
| D02 | External oracle (`code/f24c` ledger + check), never the engine's index | prompt 7B; an engine that rolls back its own index would otherwise grade itself |
| D03 | d1s v1 rows superseded; oracle gained `-prior` (seed copy-source states from the base ledger) | v1 reported ack_without_source / wrong_content for copies whose source state came from the base store (kill-all 28, kill-fresh 6, EIO-fsync 2 rows); after the fix the same cuts check clean. Kept in raw/superseded/ |
| D04 | d2 reader v1 superseded; reader reloads the ledger and pins ranges with If-Match | v1 compared ranges against a stale ledger and regenerated ranges across versions (d2t, d2t2: 8 rows) |
| D05 | d3f mpu v1 superseded (5 rows) | the harness's own 40 MiB PUT (zz-big, outside the ledger) was counted as invented content, and the cuts never reached the multipart pack; mpu2 cuts inside the multipart upload and checks zz-big byte for byte |
| D06 | d1s kill-fresh rows that died before any request (6) are recorded safe | the store had no ledger yet ("no such file"), open and verify were clean; nothing was acknowledged |
| D07 | Disk full on a real private tmpfs (`unshare -m`) in addition to injected ENOSPC | prompt prefers real exhaustion where it needs no host privilege; injected rows are labelled errno |
| D08 | Power loss as a persistence-subset model (images A/B/C) | no device or dm-log-writes access; real power loss reported NOT RUN |
| D09 | HOLDOUT.md frozen in 711cd5fd at 13:03:48Z; its text says "about 13:15Z" | the text was written before the commit time was known; the first holdout receipt is 13:09:09Z, so the freeze preceded every run. The frozen text is not edited; STATE and HOLDOUT results record the correction |
| D10 | H2: 5 distinct points instead of 6 | the "first three local syscalls after the last socket write" move between runs under goroutine scheduling; two planned points coincided. Recorded, not re-picked |
| D11 | H3b end-of-run restores superseded, then rechecked | the run filled the session's scratch quota (not the store's filesystem), so restores failed for the harness; after cleanup all 19 created and unreleased backups restored exactly and the released one refused (code/h3b_recheck.py) |
| D12 | H4 v1 superseded (7 rows); v2 prunes history so gc can free space | v1 kept every version, so gc freed nothing and recall-after-free never had room |
| D13 | H4 m64r reverse drop-after was not exercised (the offload failed locally with ENOSPC after one PUT); added H4_PUT_EVERY and ran m64d with 1 | the frozen rule ("offload with drop-after while full") is kept; m64d is the run where the drop actually hit a PUT |
| D14 | M2 sweep is post-freeze evidence, not a holdout pass | designed after seeing the miss; reported as F24-012 |
| D15 | F23-013 re-rated from MEDIUM to HIGH as F24-001 | DELETE ?versionId=<never-issued id> deletes the current object; with keep-versions 0 nothing can restore it. That is a destructive lifecycle defect, not only a compatibility gap |
| D16 | F24-001 patch refuses version addressing instead of implementing it | the engine's contract (section 7c) has no S3 Versioning API; refusing matches DeleteObjects and copy-source handling; "null" stays accepted as the unversioned id; HEAD gets a status-only error |
| D17 | Patch shifts the source-map line numbers (`patches/tocshift.py`) | validate.sh fast failed on run 1: "entry 54 ... line 125633 is not immediately preceded by a section-header divider" (raw/tests/p49/validate-run1-fail.txt); run 2 PASS |
| D18 | No recovery-architecture prototype | time went to the four 7C domains, the holdout and the patch; 7D delivered measurements and ideas (I001-I004). This is one reason the verdict is LIMITED |
| D19 | No package installs (boto3), no cgroup or loop-device setup | the prompt forbids global changes and installs named only by things read; those lanes are NOT RUN |
| D20 | Close LIMITED, not COMPLETE | all four 7C domains have real coverage with 0 unsafe rows, but replication, SDK replay, real media, cgroup memory, takeover concurrency, cache poisoning and the 7D prototype are excluded, and the holdout missed M2 |

## Decision table

| mechanism | actual benefit (measured) | complete costs | conditions | evidence level | alternatives | disposition |
|---|---|---|---|---|---|---|
| F24-001 refuse ?versionId on single-object GET/HEAD/DELETE | removes a destructive path: patched DELETE ?versionId returns 400 and the object survives 4 pruning passes | 1 dispatch check + test; clients that relied on the silent behaviour now get 400; source-map shift | any store; worst with history pruning | patch tested: vet, targeted, authority 174.5 s, validate vectors+fast PASS; mutant M1 caught | implement S3 version addressing (much larger, new contract) | INTEGRATE_CANDIDATE |
| S3 version addressing (GET/DELETE a specific version) | none measured | new API surface, authority and retention interactions, listing (?versions) | only if versioned S3 clients must be supported | none | F24-001 refusal | HOLD |
| Bounded-memory mark (F24-I003) | none yet; addresses 1.29 GiB pass peak at 10^6 | spill I/O, slower pass, new code in maintenance | stores above ~10^6 objects or tight memory | measurement only | larger memory limits; I004 | DEEPEN |
| Pass admission against GOMEMLIMIT (F24-I004) | none yet; would turn a killed server (as2560) into a skipped pass | estimate code; risk of refusing passes needlessly | memory-limited deployments | measurement only | I003 | DEEPEN |
| Incremental namespace checkpoint (F24-I001) | none yet; full replay is 1.3-1.6 s / 550 MiB at 10^6 vs 0.29 s with a checkpoint | new persistent format, fences, crash cuts, compatibility | large stores with frequent unclean stops | measurement only | current v4 checkpoint republished after open (2.5 s) | DEEPEN |
| Scoped verify trusting prior proofs (F24-I002) | none measured | policy change: trusts an earlier verification | routine integrity checks | none | full verify -deep (9.1 s / 1.79 GiB at 10^6) | HOLD (owner policy) |
| Classify EMFILE/ENOMEM as 503 resource limit (F24-I005) | clearer operator signal | small patch | fd-limited deployments | observation (F24-005) | document the message | DEEPEN |
| Internal metadata reserve when the floor is 0 (F24-I008) | none yet; would remove the reserve-0 wedge | a few MiB per store | reserve 0 configurations | observation (F24-003) | document reserve 0 as unsafe | DEEPEN |
| Non-zero exit when offline gc/repack cannot seal (F24-004) | correct automation signal | small patch | full filesystems | observation | read the log | DEEPEN |
| Full audit on the first scheduled pass after open (F24-I009) | earlier detection after restarts | one full mark per open | stores with scheduled maintenance | measurement (F24-009) | explicit passes, verify -deep | HOLD (integrator contract choice) |
| Weaker sync, skipped verification or history deletion to speed recovery | would cut open/verify time | breaks contracts 1-4 | never | prompt rule | the ideas above | REJECT |

Gap to production: every DEEPEN row is unbuilt; F24-001 needs the integrator's milestone and final Q1
qualification (root and both authority lanes) on the then-current head; no real media, provider or replication
validation was done.

## Unqualified operations, ranked fixes and remaining validation

While F24-001 is unfixed (it reproduces on research/next 75e1846b), these must not be considered qualified:
single-object GET, HEAD or DELETE carrying a `versionId` other than empty or `null` through `zeros3 serve`;
any S3 SDK, CLI or lifecycle script that deletes or reads specific versions; and history pruning
(keep-versions 0) on stores reachable by such clients. Memory-limited deployments near 10^6 objects are not
qualified for scheduled maintenance or verify -deep until F24-002 is addressed or the limit is sized to the
measured peak (RECOVERY_COST.tsv).

Ranked candidate fixes, with integration dependencies:
1. F24-001 refusal (logic-only patch on heads whose source map moved, then `patches/tocshift.py`); depends on
   nothing else; conflicts only with other source-map edits such as F23 P4. Needs Q1 root and both authority
   lanes on the integration head and a real SDK replay (F24-I013).
2. Non-zero exit when offline gc/repack cannot seal (F24-004) and errno-classified 503 for EMFILE/ENOMEM
   (F24-I005): independent, small.
3. Metadata reserve at floor 0 (F24-I008), tmp sweep at open (F24-I011), stale multipart abort (F24-I007),
   idempotent release result (F24-I010): independent; I007 should land before F23 P3 is turned on by default.
4. Pass admission against GOMEMLIMIT (F24-I004), then bounded-memory mark (F24-I003): I004 first, because it
   turns a kill into a refusal without changing the mark.
5. Recovery architecture (F24-I001, F24-I006, F22-I001): a format change; needs the D1 cut lanes, the power
   model and fresh mutants before integration.

Uncovered cases and actual limits are listed in METHOD.md (exclusions) and FAILURE_MODEL.md (not modelled).
Real-media and provider validation would still need: power cuts on real devices with volatile write caches
(the model here assumes only synced sizes survive), filesystems other than ext4/tmpfs, a real object store's
consistency and throttling behaviour, TLS, cgroup v2 memory limits, and stores above 10^6 objects.
