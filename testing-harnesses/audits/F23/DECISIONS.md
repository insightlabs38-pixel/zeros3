# F23 decisions

Evidence levels: CONFIRMED-HOLDOUT (frozen holdout, 3 rotated repetitions at r80 plus A/A, screens at r20/rj/rf,
independent read-back and verify after every lane), CONFIRMED-DEV (dev set, real signed HTTP), MODEL, UNTESTED.
Benefits are medians at 80 ms RTT, 100/100 Mbit shared, on the holdout unless marked dev.

| mechanism | actual benefit | complete costs | conditions | evidence | alternatives | disposition |
|---|---|---|---|---|---|---|
| P1 scan windows: uncached whole-pack scans read the remote body in 8 MiB windows, one GET each, with the next window in flight | recall 101.0 -> 6.43 s (15.7x), restore -mode local 101.8 -> 7.48 s (13.6x), tier move 1.30x, scrub 1.40x; requests 1,144 -> 7 per 37.4 MB; same bytes | +16 MiB buffer per scanning file (RSS recall 23 -> 43 MiB, scrub 29 -> 64 MiB); one more goroutine per scan; windows are not cached (unchanged cache trust) | any remote body read by Read (not ReadAt) on an uncached scan file; gain grows with RTT (r20 and rj in RESULTS) | CONFIRMED-HOLDOUT; tests TestF23ScanWindow* (exact, faults, seek, cancel) | I001 depth 2 + cross-pack prefetch (~1.5x more), I009 pack parallelism, I003 BDP-sized windows | INTEGRATE_CANDIDATE |
| P1 forward header stream + P2 deep lookahead (verify -deep) | 31.5 -> 9.27 s (3.40x); GETs 1,132 -> 24 (dev); identical verdicts | bytes 1.068x of incumbent (both passes still read every remote byte); RSS 100 -> 125 MiB; prefetch plans up to aheadBytes (4-16 MiB) ahead | verify -deep on stores with remote packs | CONFIRMED-HOLDOUT; TestF23DeepVerifyFewGetsAndExact, TestF23DeepVerifyFaults (5 fault kinds x prefetch on/off), TestF23ForwardReaderAnyOrder | I002 one merged pass (-45% bytes) | INTEGRATE_CANDIDATE |
| P3 pipelined offline offload (lookahead 1) | 9.52 -> 8.20 s (1.16x) holdout; 11.3 -> 7.8 s dev (screen, overlapped a race test) | crash state: up to lookahead+1 verified objects without sidecar or stub (incumbent: 1); +1 group of staging memory and files open | offline offload of several groups; benefit grows with group count and RTT | CONFIRMED-HOLDOUT for speed; crash safety only by in-process hooks (TestF23OffloadPipelinedCrashes, ...EndpointFailure) | I008 online variant | DEEPEN (ships default-off; default change only after F24 orphan accounting) |
| Cached header pass for verify (I002) | MODEL: -45% verify bytes | weakens "header bytes read straight from the object" unless restated | verify -deep | UNTESTED | P2 alone | HOLD |
| Foreground two-class admission (I004/I005) | MODEL: sparse p99 196 -> ~100 ms under bulk load | bulk throughput; new class plumbing | working set > caches, mixed load | CONFIRMED-DEV problem, UNTESTED fix | pacing only | HOLD (next experiment in IDEAS) |
| Replication in-batch retry (I006) | dev: avoid 2.0x wall / +35% bytes per dropped window | protocol change on both endpoints | protocol3 batches with transient faults | CONFIRMED-DEV problem, UNTESTED fix | per-object fallback (today) | HOLD |
| Incremental managed backup (I007) | dev/holdout: create re-reads 100% of remote payload per run | DF38 authority for the prior artifact; fresh checks | repeated backup create | CONFIRMED problem, UNTESTED fix | none | HOLD (DF38 owner) |
| More prefetch/coalescing for one-shot sparse reads | none measurable: p50 ~1 RTT already | memory, overfetch | cold sparse 4 KiB | CONFIRMED-HOLDOUT (fgsparse INC = CAND) | - | REJECT under measured conditions |
| Replication protocol changes for throughput | none: 1.16x of link floor; no-op rerun 1 request | - | protocol3 | CONFIRMED-DEV | - | REJECT under measured conditions |
| P4 source-map renumbering (F23-P4-source-map.diff, code/tocfix.py) | validate.sh fast passes on the patched file (it failed on the stale map) | none at run time; any other patch above it needs tocfix.py rerun | P1-P3 stacked on 3ab035dd; on 5212a605 or a subset, regenerate with tocfix.py | CONFIRMED (raw/tests/validate-fast-p1234.txt) | hand-edit the map | INTEGRATE_CANDIDATE with P1/P2 |
| Network-aware representation pricing (I010) | dependency lane: a delta read is 56-104 serial rounds (4.85-9.22 s vs 0.37 s chunked) at 80 ms; the optimizer's local model priced it at 71-91 ms | pricing needs an RTT or "remote cold" term; may keep more history un-deltaed (6.17-5.79 MB vs 6.73 MB stored) | cold, offloaded stores read with RTT >= 20 ms | CONFIRMED problem (raw/dl), UNTESTED fix | batch the delta's base/record reads (I013) instead of changing pricing | DEEPEN (owner DF53 with I013) |
| Refuse versionId on single-object requests (I014) | DELETE ?versionId=<history id> removes the current object today (204); GET/HEAD serve the current bytes | callers that send versionId=null must keep working | any client that sends versionId | CONFIRMED defect (raw/compat/versionid.txt), UNTESTED fix | document only | FIX in the owning DF (not F23's patch set) |

## Gap to production
- Implemented and tested: P1, P2, P3 as native patches on 3ab035dd (P1-P3 apply cleanly to research/next
  5212a605; P4's map numbers are for 3ab035dd), targeted engine tests with HTTP-level faults (15 PASS), race
  run of the F23, DF22 remote and DF31 offload tests (PASS after the crash test's hook fix), go vet, gofmt,
  validate.sh fast PASS on P1-P4, holdout confirmation, remote-state faults on both builds.
- Not built or tested on 5212a605 (apply check only).
- Proposed, not tested: real providers (AWS, GCS, R2, MinIO), TLS, real WAN loss and reordering, multi-tenant
  endpoints, power loss, subprocess kills at P3 hooks (in-process panics only), window sizes adapted to BDP.
- Untested invariants: P3 orphan reclamation when the source pack changes between crash and rerun; P1 window
  memory under many concurrent scans (online maintenance plus CLI); P2 lookahead under a near-full disk cache.

## Remaining canonical qualification (Q1 NEXT_DF_QUALIFICATION.md) before any integration
| lane | command | F23 status |
|---|---|---|
| fast | `scripts/validate.sh fast` | PASS on P1-P4 (raw/tests/validate-fast-p1234.txt, 312 s); FAIL on P1-P3 without P4 (stale source map) |
| root suite | `Q_OUT=.../raw/qual T1_TIMEOUT=40m scripts/validate.sh root-qualify` | NOT RUN (strict gate, new test file must join the baseline) |
| targeted race | `go run ./harness/t1run -mode race -run '^(TestF23|TestDF22Remote|TestDF31Offload|TestDF38)' -test-timeout 30m ...` | partial: `go test -race` on TestF23, TestDF22Remote, TestDF31OffloadCuts PASS (raw/tests/race-*.txt; t1run and TestDF38 NOT RUN) |
| authority | `scripts/validate.sh authority` | NOT RUN |
| authority race | `scripts/validate.sh authority-race` | NOT RUN |
| fuzz | `go test -run '^$' -fuzz '^FuzzRemote...' -fuzztime 30s` on Content-Range and sidecar parsers | NOT RUN (P1-P3 add no parser) |
| milestone multi-lane | `scripts/validate.sh qualify OUT SCRATCH` | NOT RUN |
Evidence a batch must commit: raw/qual/summary.tsv, t1-normal.json.gz, test binary and engine SHA-256.
F23 assigns no authority to integrate; these are the owner's DF lanes (DF53/DF54 candidates in HANDOFF.tsv).
