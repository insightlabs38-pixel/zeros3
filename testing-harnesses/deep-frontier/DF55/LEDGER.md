# DF55 ledger (append-only)

## Pins
- Source: research/next cab7cb4d (DF54 close, DF54_PARTIAL); engine zeros3.go sha256 prefix dd7524ab
- Frozen main 2ac9caba (untouched). Toolchain go1.27.0. Duet evidence: audit/df-f7-f14 F24 close 50ec6ae2 (read only).
- Run token: 288813abc37ec15cb8b1dbe8ef6c5331 (claimed 2026-12-08T08:02:16Z, lease 45 min)

## Milestones
- 2026-12-08T08:02:16Z claim (lease until 2026-12-08T08:47:16Z)
- 2026-12-08T08:06:10Z D55-V: F24-001 reproduces on DF54 dd7524ab via real signed requests (raw/dispatch/repro-df54-dd7524ab.txt): DELETE ?versionId=<never issued> -> 204, current deleted, gone after keep-versions-0 passes. Same class found in dispatch: DELETE ?tagging deletes object, PUT ?tagging replaces bytes with XML, DELETE /b?cors deletes empty bucket, PUT ?versioning -> 200. Batch DeleteObjects already refuses per-key VersionId; copy source already refuses versionId.
- 2026-12-08T08:06:10Z D55-V implemented: refuseUnsupportedQuery before dispatch (malformed query 400, non-"null" versionId 400, unsupported subresources and partNumber-without-uploadId 501); tests TestDF55* (lease until 2026-12-08T08:51:10Z)
- 2026-12-08T08:14:52Z D55-V boto3 1.35.36 replay (raw/dispatch/sdk-*): on dd7524ab GetObject/HeadObject VersionId=<hist> served current bytes, DeleteObject VersionId deleted current, PutObjectTagging/PutObjectAcl replaced bytes (123/0 B), DeleteObjectTagging deleted, PutBucketVersioning OK, DeleteBucketCors deleted empty bucket; candidate refuses all (400/501), state intact, VersionId=null serves current.
- 2026-12-08T08:14:52Z D55-O operability: F24-004 offline gc/repack fail on any failed seal (errMaintenanceIncomplete); F24-005 EMFILE/ENFILE/ENOMEM -> 503 SlowDown, not "corrupt"; F24-006 retried release recognised via tombstone (AlreadyReleased, registry unchanged; DF38 crash test assertion updated from "error" to "recognised and unchanged"); F24-008 pack-*.tmp older than 15 min removed at segment-owner open (lease until 2026-12-08T08:59:52Z)
- 2026-12-08T08:23:35Z F24-005 real serve under prlimit nofile 16, 60 concurrent GETs x3 (raw/emfile): dd7524ab InternalError "manifest unavailable or corrupt ... too many open files"; candidate 177 x 503 SlowDown, 3 x 200.
- 2026-12-08T08:23:35Z D55-R scan windows (F23-P1 rebased, format-2 header fix by delegated map, bounded): 4 MiB windows, <=2 per scan, process budget 64 MiB (over budget -> pre-DF55 direct read, never blocks), cancel+wait on drop/Close, pooled buffers; checkPackRecords forward reader skips gaps > window with one small GET instead of downloading them.
- 2026-12-08T08:23:35Z D55-D NEW DEFECT: verify -deep chunk pass read offloaded records through the remote page/disk cache; warm cache + damaged remote payloads -> 4 of 6 reported (cold control 6/6). Fix: deep pass streams each offloaded pack holding a referenced chunk once, uncached, through verifyPackFile; chunks with a copy in a passing pack proven; failing pack's cached pages invalidated and chunks re-read; verifyPacks reuses verdicts (no second stream). Supersedes F23-P2 lookahead (not integrated). (lease until 2026-12-08T09:08:35Z)
- 2026-12-08T08:32:55Z D55-D deep pass: verifyPackFileSeed seeds the memory page cache from the verified-from-object stream (pages still checked per read) so the whole-object pass hits it; unit: deep verify 333 -> 24 GETs, 31.9 -> 17.9 MB; recall unit 544 -> 8 GETs. remoteDeepStream=false is the control.
- 2026-12-08T08:32:55Z cost map (DF54 dd7524ab, ext4-on-virtio, raw/costmap): 1 KiB PUT 19.7 KB device writes, 4.1 write syscalls (durable publication: DF56); 4 MB PUT rchar 2.0x logical (one publication-gate read-back, kept); r4k GET rchar 122 KB (30x, whole-chunk digest: format/DF56+); tiny GET opened the segment once per request for its manifest record.
- 2026-12-08T08:32:55Z D55-F serving manifest reads borrow descriptors from the pack FD cache (packHandles.fds): 400 tiny GETs openat 437 -> 42; p50 0.27 -> 0.26 ms (4 interleaved reps, within noise: syscall-only win).
- 2026-12-08T08:32:55Z dev lanes (F23 harness, dev set, r0 + r80) running; INC r80 recall 119.9 s / 1379 GETs, verify -deep 33.2 s / 1126 GETs (lease until 2026-12-08T09:17:55Z)
- 2026-12-08T08:40:40Z dev lanes (dev set 15 objects 95.7 MB, real serve backend + netproxy + loadgen, raw/dev): r80 INC->CAND recall 119.9->6.8 s
  (GETs 1379->13), tier move 9.6->6.9, scrub 7.1->4.8, verify -deep 33.2->5.3 s (GETs 1126->22, 84.8->45.2 MB), restore local
  120.4->7.3 s; all checks exact; peak RSS recall 20->36 MB, verify -deep 120->159 MB, restore 27->51 MB. First CAND run used a
  stale binary (built before D55-R; kept as conf-stalecand, not evidence). r0 unshaped parity.

## Frozen h55 (committed before the set or any h55 store exists)
- INC = DF54 dd7524ab, binary sha256 117df56c2f4d0561; CAND = zeros3.go a73edb6d, binary 56f2f272045b9839 (CGO_ENABLED=0 -trimpath).
  Tools: netproxy 90e8167127f1f525, loadgen 7bae98eecef3fbff (F23 code at 50ec6ae2, code/lanes).
- Set h55 = code/lanes/data/mkset.py "h55" (rule in the code: 3 largest unused lib*.so.*, 5 Python 3.13 package tars, 2 x 6 MiB seed 5501).
  Store built and offloaded by INC via setup_store.sh (ENC lzrc), unshaped; every lane starts from the same snapshot pair.
- Plan code/lanes/h55.plan: h80 (80 ms, 100/100 Mbit) 3 reps alternating order; h0 unshaped 3 reps; hj (40 +-10 ms, 200 Mbit) 1 rep.
  Lanes recall, tiermove, scrub, verifydeep, backup, restore (-mode local). Medians of 3, no outlier removal, failures kept.
- R1 exact: every lane rc 0; every check bad=0 read_rc=0 verify_rc=0 corrupt=missing=invalid=0 (both arms).
- R2 h80 median wall CAND/INC: recall <= 0.20, restore <= 0.25.  R3 h80 verifydeep <= 0.50.  R4 h80 tiermove, scrub <= 0.90.
- R5 h0 every lane <= 1.15; hj recall, verifydeep, restore <= 1.00 (one rep, reported).
- R6 h80 proxy GETs (median): recall <= 0.05x, verifydeep <= 0.10x.  R7 peak RSS median per lane and regime: CAND <= INC + 64 MiB.
- R8 any later engine change: one h80 rep of all lanes on the final binary, R1 exact and R2/R3 thresholds, before close.
(lease until 2026-12-08T09:25:40Z)
- 2026-12-08T08:47:59Z h55 lanes started 08:41:31Z (conf.sh h55.plan, background). Light work only meanwhile; one 45 s fuzz (FuzzDF55QueryRefusal, PASS) overlapped h80-r1-INC tiermove/scrub (noted).
- 2026-12-08T08:47:59Z D55-B F24-003 ballast (engine after the frozen CAND: R8 spot check required): serve -reserve-free-mib 0 keeps SPACE-BALLAST (2 MiB, when >= 8 MiB free); delete ENOSPC releases + retries once; passes (online, offline gc/repack apply) release it when < 2 MiB free, recreate when >= 8 MiB. 32 MiB tmpfs wedge (code/wedge.sh, raw/wedge): DF54 69/507 deletes, 0 B free, PUT 507, gc rc 0 with failed seal; candidate 475/475 deletes, PUT 200, gc rc 0, keep-versions 0 -> 33.2 MB free after gc. TestDF55SpaceBallastLifecycle. (lease until 2026-12-08T09:32:59Z)
- 2026-12-08T08:50:14Z heartbeat: h55 running; added TestDF55ResourceLimitNotCorruption, TestDF55ManifestReadsReuseDescriptors (packOpens counter), chunk-level attribution in the cache-independence tests; IDEAS draft (lease until 2026-12-08T09:35:14Z)
- 2026-12-08T09:00:36Z h55 in progress: h80 r1/r2 CAND verify -deep 76.1/75.9 s vs INC r1 80.3 s (R3 <= 0.50 will FAIL for frozen CAND 56f2f272): proxy shows 10 x 4 MiB windows + 1,254 page GETs; the 82 MB of offloaded packs exceed the 64 MiB memory cache, so seeded pages are evicted before the whole-object pass. Revision D55-D2 (not in frozen CAND): seed also writes the disk cache, as fill does; TestDF55DeepVerifySeedsDiskCache (memory cache 64 KiB: 18 GETs / 6.88 MB for 6.75 MB of packs; mutant without disk seed 110 GETs / 13.5 MB). Also scanWindow refunds its own charge. Needs fresh confirmation (new frozen set). Two focused test runs (~3 min CPU) overlapped INC r2 recall (network-bound). Source map regenerated (code/tocfix.py). (lease until 2026-12-08T09:45:36Z)

## Frozen h55b (fresh confirmation of revision D55-D2 = the final engine; committed before the set or any h55b store exists)
- INC = DF54 binary 117df56c2f4d0561 (as h55). CAND = zeros3.go 29211977 (git 8fe3c042), binary a53354281d9f2af0; it is also the
  R8 final-binary check. Set h55b = mkset.py "h55b" (library ranks 4-6 of the h55 rule, five other Python 3.13 package tars, 2 x 6 MiB
  seed 5502), built and offloaded by INC as h55. Plan code/lanes/h55b.plan: b80 3 reps, b0 3 reps, alternating order, all six lanes.
- Rules R1-R7 exactly as h55 with b80 for h80 and b0 for h0 (no jitter regime); evaluator code/h55_eval.py with R80=b80 R0=b0 RJ=.
- h55 results stay as evidence for the frozen CAND 56f2f272 whatever h55b shows. (lease until 2026-12-08T09:49:21Z)
- 2026-12-08T09:13:47Z heartbeat: h55 rep 3 INC lanes; README/IDEAS drafts; code/mutants.sh prepared (lease until 2026-12-08T09:58:47Z)
- 2026-12-08T09:35:17Z h55 RESULT for frozen CAND 56f2f272 (raw/h55/rules.txt; set 10 objects 317 MB, 82 MB offloaded): R1 PASS (72 receipts exact),
  R2 PASS recall 15.00/228.63 s = 0.066, restore 16.41/230.35 = 0.071; R3 FAIL verify -deep 76.05/78.06 = 0.974; R4 PASS tier move 0.742,
  scrub 0.738; R5 PASS h0 all lanes (0.74-1.05), hj recall 0.083, restore 0.095, hj verify -deep FAIL 69.38/47.41 = 1.463; R6 recall PASS
  24/2606 GETs, verify -deep FAIL 1280/3045; R7 PASS everywhere (max +55.2 MiB, h0 verify -deep). Verdict for 56f2f272: PARTIAL (verify
  -deep rules failed; cause: seeded pages evicted from the 64 MiB memory cache before the whole-object pass). Revision D55-D2 goes to h55b. (lease until 2026-12-08T10:20:17Z)
- 2026-12-08T09:41:48Z heartbeat: h55b lanes running since 09:35:35Z (set 10 objects 62.4 MB, 31 MB offloaded: below the 64 MiB memory cache, so h55b does not exercise the eviction case; a labelled development rerun on the h55 store follows) (lease until 2026-12-08T10:26:48Z)
- 2026-12-08T09:52:54Z h55b RESULT for final CAND a5335428 (raw/h55b/rules.txt; set 10 objects 62.4 MB, 31 MB offloaded): R1 PASS (72 exact), R2 PASS
  recall 4.87/85.30 = 0.057, restore 5.11/85.58 = 0.060; R3 PASS verify -deep 4.02/23.66 = 0.170; R4 PASS tier move 0.702, scrub 0.701;
  R5 b0 PASS except verify -deep FAIL 1.23/0.98 = 1.256 (> 1.15); R6 PASS recall 9/980, verify -deep 14/783 GETs; R7 PASS (max +41.9 MiB).
  R8 (final binary) covered by h55b. Verdict for the final engine: PARTIAL (one frozen rule failed: unshaped verify -deep regression).
- 2026-12-08T09:52:54Z development diagnostics after h55b (not confirmation; reused inputs; raw/h55b/diag.log, raw/dev-after): unshaped verify -deep on the
  h55b store, 3 interleaved reps: INC 1.06/0.99/0.99, c3 (no disk seed) 1.20/1.24/1.17, c5 1.29/1.11/1.10 s: the cost is the whole-pack
  stream (pack digest, every record decoded), not the disk seed. c5 on the h55 store: verify -deep 11.7 s / 36 GETs at 80 ms (INC 78.1,
  c3 76.1) and 7.9 s at 40+-10 ms (INC 47.4, c3 69.4). (lease until 2026-12-08T10:37:54Z)
- 2026-12-08T10:02:56Z mutants (code/mutants.sh, raw/mutants/results.txt): 14/15 killed. M9 (no invalidation of a failing pack) first survived: the
  restart test's stream seeding replaced the stale pages; TestDF55DeepVerifyWarmMemoryCache (same process, warm memory pages) kills it.
  M15 (download wide gaps) survives: equivalent in practice (needs a record wider than a 4 MiB window). Final engine 06fcfb4f = 29211977
  + source-map digits (code/tocfix.py from DF54's map); binary 23c0becc differs from the confirmed a5335428 only in the embedded build
  IDs (cmp: 152 bytes, same size). (lease until 2026-12-08T10:47:56Z)
- 2026-12-08T10:08:19Z fast PASS on 06fcfb4f (1742 + 247 skip; raw/fast.log). Authority-lane premise check (raw/authority-premise): three payload-damage
  deep-verify tests failed under retire-all (damaged CDC records are retired, not live): classified g1CDCSpecific "corruption" with a
  DF55 G1 ledger rule (verify-deep-finds-corruption, damage-fails-closed), then PASS under the hook. Root-qualify next. (lease until 2026-12-08T10:53:19Z)
- 2026-12-08T10:13:00Z heartbeat: root-qualify running (Q_OUT=raw/qual T1_TIMEOUT=40m Q_UPDATE_COSTS=1, git e640d7a3); README/IDEAS drafts (lease until 2026-12-08T10:58:00Z)
- 2026-12-08T10:17:18Z root-qualify attempt 1 (test binary of git e640d7a3) stopped at ~85/2343 (raw/qual-attempt1): TestDF45ProducerIdentity FAIL
  (rgProducerSource stale after DF55's producer-code edits; regenerated with ZEROS3_PRODUCER_UPDATE=1: one constant, engine now
  a3d9dfa2); TestP3_RepackCrashPointsWithPipelinedStaging: Go runtime "marked free object in span" (the known
  Go 1.27.0 P3 heap-corruption flake, Z4-P8 root_race attempt 2). Measuring its rate on DF54 vs DF55 test binaries (code/flake.sh). (lease until 2026-12-08T11:02:18Z)
- 2026-12-08T10:22:18Z flake rate (code/flake.sh, 4 concurrent, 2 x 40 per binary, raw/flakes): TestP3_RepackCrashPointsWithPipelinedStaging Go runtime
  heap fault DF54 test binary 7/80, DF55 8/80: pre-existing, unchanged. R8 on the final binary f65392ec (engine a3d9dfa2; raw/r8): b80
  recall 4.78 s (0.056 of h55b INC median), restore 5.20 (0.061), verify -deep 4.01 (0.169), 9 / 14 GETs, every check exact: PASS.
  Root-qualify attempt 2 next. (lease until 2026-12-08T11:07:18Z)
- 2026-12-08T10:24:38Z heartbeat: root-qualify attempt 2 running (engine a3d9dfa2, git 4d2544fb); IDEAS Q55-1 heap-fault row (lease until 2026-12-08T11:09:38Z)
- 2026-12-08T10:33:27Z root-qualify attempt 2 PASS (raw/qual; command Q_OUT=testing-harnesses/deep-frontier/DF55/raw/qual T1_TIMEOUT=40m Q_UPDATE_COSTS=1
  scripts/validate.sh root-qualify; git 4d2544fb, engine a3d9dfa2, test binary 9440cf3a, production 99b331f6): 2343 = 2095 pass + 248
  policy skip, 0 failing, no acknowledgement; vs DF54 baseline +21 (20 TestDF55* + FuzzDF55QueryRefusal), none removed, no PASS->SKIP;
  costs refreshed. Authority next. (lease until 2026-12-08T11:18:27Z)
- 2026-12-08T10:43:05Z heartbeat: authority running (hook lane); TestP3_RepackCrashPointsWithPipelinedStaging failed 0.00 s at ~54 (signature check after the stage) (lease until 2026-12-08T11:28:05Z)
- 2026-12-08T10:58:20Z authority (Q_OUT=raw/authority T1_TIMEOUT=40m scripts/validate.sh authority; test binary 9440cf3a): attempt 1 hook 1985 + 237 + 1
  fail TestP3_RepackCrashPointsWithPipelinedStaging (runtime heap fault, raw/authority-attempt1), native 109 + 11; same command rerun
  with Q_ACK=raw/ack-authority.tsv (one prior-failure, evidence raw/flakes): PASS hook 1986 + 237, native 109 + 11. G1 ledger
  (g1_ledger.py --evidence authority.json authority-native.json): exit 0, 319 tests, 36 invariants (a first call with the native file
  only exited 1 for two hook-lane declarations; kept as g1-ledger-native-only.txt). Targeted race next. (lease until 2026-12-08T11:43:20Z)
- 2026-12-08T11:03:48Z targeted race attempt 1 (raw/race-attempt1; 43 tests): 42 pass, TestP3_RepackCrashPointsWithPipelinedStaging DATA RACE:
  stagePackWithin's deferred restore of the template compressor (zeros3.go 35754) vs a stageRecordsParallel window worker (36125),
  after a panic unwound through addEncoded with the next window still in flight: the cause of the Q55-1 heap faults. D55-S fix: a
  deferred wait for the in-flight window on every exit (error paths already waited explicitly). Fixed test binary under -race: PASS,
  no DATA RACE. Engine changes again: requalification (root, authority, race) and R8 follow. (lease until 2026-12-08T11:48:48Z)
- 2026-12-08T11:05:48Z source map (tocfix from DF54's map) and producer table regenerated after D55-S: engine 7d13ee64 (lease until 2026-12-08T11:50:48Z)
- 2026-12-08T11:11:49Z D55-S effect (raw/flakes): non-race heap faults 4/120 after the fix vs 15/160 before (DF54 7/80, DF55-pre 8/80); 12 -race runs
  0 DATA RACE, 0 faults. Residual faults are sweeper "found pointer to free object" with orphaned packWriter goroutines of earlier
  simulated crashes alive; no unsafe in zeros3.go; cause open (IDEAS Q55-1). R8 on final engine 7d13ee64 (binary 09168c9f, raw/r8):
  recall 4.78 s (0.056), restore 5.14 (0.060), verify -deep 4.02 (0.170), all checks exact: PASS. Earlier qual/authority evidence of
  engine a3d9dfa2 kept as raw/*-attempt2-engine-a3d9dfa2. Root-qualify attempt 3 next. (lease until 2026-12-08T11:56:49Z)
- 2026-12-08T11:20:01Z heartbeat: root-qualify attempt 3 running on 7d13ee64; residual P3 heap fault once at ~150 (lease until 2026-12-08T12:05:01Z)
- 2026-12-08T11:23:14Z root-qualify attempt 3 on final engine 7d13ee64: run 1 2094 + 248 + 1 fail (TestP3_RepackCrashPointsWithPipelinedStaging, runtime
  heap fault; raw/qual-attempt3-run1); same command with Q_ACK=raw/ack-qual.tsv (one prior-failure, evidence raw/flakes): PASS 2343 =
  2095 pass + 248 skip (raw/qual); +21 vs DF54 baseline, none removed, no PASS->SKIP; costs refreshed. Authority next. (lease until 2026-12-08T12:08:14Z)
- 2026-12-08T11:29:26Z heartbeat: authority on final engine running (lease until 2026-12-08T12:14:26Z)
- 2026-12-08T11:49:57Z authority on final engine 7d13ee64 (test binary 6f11e545): run 1 hook 1984 + 237 + 2 fail (TestFB03_ConcurrentSinksLinearizable
  "not readable outside the retired packs"; TestDF46ColdCarryRefusesDamage "intact dictionary not kept"; raw/authority-attempt3-run1),
  native 109 + 11. Same-batch hook evidence (raw/flakes/hook-df46-fb03.txt, ZEROS3_G1_RETIRE_ALL=1, 4-way, 20 each): FB03 DF54 6/20
  vs final 8/20, DF46 DF54 1/20 vs final 1/20. Same command with Q_ACK=raw/ack-authority-final.tsv (two prior-failure): PASS hook 1986
  + 237, native 109 + 11. G1 ledger (both evidence files) exit 0. Targeted race next. (lease until 2026-12-08T12:34:57Z)
- 2026-12-08T11:54:16Z targeted race PASS (raw/race; 48 tests incl. P3/Repack/PackCompression crash points, DF46 cold carry: 48 pass, 0 DATA RACE);
  static PASS (raw/static.txt: gofmt, vet, stdlib only, no new imports, cgo 0, go.mod without require, reproducible build 060bfef9,
  production build 09168c9f, source maps, identity 31 commits). baseline-normal.tsv refreshed from raw/qual/summary.tsv. Close
  DF55_PARTIAL, lease released.

## Decisions
| ID | decision | evidence |
|---|---|---|
| D55-V | adopted: refuse versionId / malformed query / unsupported subresources before dispatch (F24-001 class) | raw/dispatch, TestDF55*Refused, fuzz |
| D55-O | adopted: F24-004 seal failures fail offline gc/repack; 005 resource limits 503; 006 idempotent release; 008 stale staging | raw/emfile, TestDF55*, DF38 crash test |
| D55-B | adopted: space ballast with the floor off (F24-003) | raw/wedge, TestDF55SpaceBallastLifecycle |
| D55-R | adopted: bounded scan windows (F23-P1 rebased) | h55/h55b R2/R4/R6, TestDF55Scan* |
| D55-D/D2 | adopted with PARTIAL: streamed remote proof + page-cache seed (supersedes F23-P2); unshaped verify -deep 1.256x | h55 R3/R6 FAIL, h55b R3 PASS R5 FAIL |
| D55-F | adopted: serving manifest reads use the FD cache (syscalls only) | raw/costmap |
| D55-S | adopted: wait for the staging window on panic (race lane) | raw/race-attempt1, raw/flakes |
| defer | F23-P3, F22-P1 presize, F24-007, F24-002 memory, sub-chunk digests, durable publication | IDEAS.md |

## Identities
Final zeros3.go 7d13ee64 (git f96fc176 and later docs); production binary 09168c9f; test binary 6f11e545 (root, authority); race binary
483b27e7. h55 CAND 56f2f272 (zeros3.go a73edb6d); h55b CAND a5335428 (29211977); INC DF54 117df56c. Tools: netproxy 90e81671, loadgen 7bae98ee.

## Reproduce (Linux amd64, Go 1.27.0, python3; scratch outside Git)
```sh
D=testing-harnesses/deep-frontier/DF55; w=/tmp/df55; mkdir -p $w/bin
git show cab7cb4d:zeros3.go > $w/inc.go && (cd $w && CGO_ENABLED=0 go build -trimpath -o bin/zeros3-df54 inc.go)
CGO_ENABLED=0 go build -trimpath -o $w/bin/zeros3-cand zeros3.go
(cd $D/code/lanes/netproxy && go build -o $w/bin/netproxy .) && (cd $D/code/lanes/loadgen && go build -o $w/bin/loadgen .)
python3 -I $D/code/lanes/data/mkset.py h55b $w/sets/h55b
export W=$w/h55b BIN=$w/bin ZBIN=$w/bin/zeros3-df54; . $D/code/lanes/f23lib.sh; start_backend; start_proxy; setnet idle 0 0 0
bash $D/code/lanes/setup_store.sh $w/sets/h55b
SET=$w/sets/h55b INC=$w/bin/zeros3-df54 CAND=$w/bin/zeros3-cand bash $D/code/lanes/conf.sh $D/code/lanes/h55b.plan
R80=b80 R0=b0 RJ= python3 -I $D/code/h55_eval.py $W/conf            # frozen rules R1-R7
# defects on DF54 vs candidate: code/repro_dispatch.sh, code/sdk_replay.sh (boto3 1.35.36), code/emfile.sh, code/wedge.sh (tmpfs)
go test -count=1 -run '^(TestDF55|TestDF38ReleaseAndInitCrashes)' . && bash $D/code/mutants.sh /tmp/mutants.txt
```
