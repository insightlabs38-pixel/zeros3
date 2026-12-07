# F22-F24 synthesis

The three audits looked at one engine from three sides: local I/O and persistence cost (F22, pin DF48
`3ab035dd`, COMPLETE), remote I/O and data movement (F23, same pin, COMPLETE) and failure, recovery and
resource bounds (F24, pin DF49 `a43758fb`, LIMITED). This file links their results; the evidence stays in
[F22](../F22/README.md), [F23](../F23/README.md) and this directory.

## Correctness debts

| debt | severity | status on research/next 75e1846b (DF50 close) | not qualified until fixed |
|---|---|---|---|
| [F24-001](FINDINGS.tsv): single-object GET/HEAD/DELETE ignore `?versionId`; DELETE naming any version deletes the current object, for good once history is pruned (keep-versions 0). First seen as [F23-013](../F23/FINDINGS.tsv) (MEDIUM). | HIGH | reproduces (raw/vidprune/vidprune-df50-75e1846b.txt); logic-only patch applies | any S3 client or tool that sends a version id on a single-object request (SDK DeleteObject/GetObject/HeadObject with VersionId, `aws s3api ... --version-id`, noncurrent-version cleanup scripts) against `zeros3 serve` |
| [F24-012](FINDINGS.tsv): the frozen holdout case for journal CRC checks missed mutant M2; a post-freeze sweep catches it at 217 of 251 positions | INFO (TEST_GAP) | test gap, no engine defect | none, but a future change to frame CRC checks is not covered by a single fixed-position test |
| [F24-002](FINDINGS.tsv): maintenance and verify memory grow about 1.32 KiB per object (1.29 GiB at 10^6); an address-space limit killed the server mid-pass (no data lost) | MEDIUM | unchanged by DF50 (not rechecked) | memory-limited deployments near or above 10^6 objects with scheduled maintenance |

F22 and F23 found no CRITICAL or HIGH defect. Nothing in F24's 850 fault rows (D1 590, D2 66, D3 117, D4 16,
holdout 61) lost an acknowledged write, served wrong bytes or deleted reachable data
([FAULT_MATRIX.tsv](FAULT_MATRIX.tsv)).

## Verified patches (none integrated)

The identifiers each patch adds (`presizeSegment`, `remoteScanWindow`, `deepPrefetch`) are absent from
`zeros3.go` at both a43758fb and 75e1846b, so none of them appears to have been integrated (name search only).

| patch | from | disposition | tested on | what F24 adds |
|---|---|---|---|---|
| F24-001 versionId refusal ([patches/](patches/MANIFEST.md)) | F24 | INTEGRATE_CANDIDATE | a43758fb: vet, targeted, authority, validate vectors+fast PASS; mutant M1 caught | applies logic-only on 75e1846b; not built there |
| P1, P2 and P4: scan windows, deep lookahead, source map ([F23 manifest](../F23/patches/MANIFEST.md)) | F23 | INTEGRATE_CANDIDATE (P1, P2 with P4) | 3ab035dd | P4 and F24-001 both renumber the source map: whichever lands second reruns its map tool (F23 `code/tocfix.py` or `patches/tocshift.py`) |
| P3 pipelined offload | F23 | DEEPEN, default off | 3ab035dd | F24 cut the incumbent offload only (0 unsafe); P3's crash state (up to lookahead+1 objects without sidecar or stub) still needs the D3 cut lanes and collect accounting before a default change |
| P1 presized active segment ([F22 patches](../F22/patches/)) | F22 | DEEPEN (failed the frozen latency rule) | 3ab035dd, DF49 tip 41bd40c9 | its zero-tail recovery was not in F24's baseline, so it was never cut; run the D1 kill/errno lanes and the power model on it first |

## Cross-layer opportunities

1. **One durable step per group.** F22's combined checksummed log (F22-I001: -50% bytes and flushes at 1 KiB,
   control only) also bears on F24-010 (lazy watermark needs `journal salvage` after a host restart) and on
   replay cost (F24-011: 1.3-1.6 s and about 550 MiB at 10^6 objects). A format change that publishes records
   and visibility in one frame could address all three. It must pass F24's D1 cut lanes and the power model
   (code/) before it is trusted; mutant M3 shows the power model detects a misplaced fsync (9 of 18 images).
2. **Memory is the shared budget.** F23's P2 deep lookahead raises verify RSS (100 to 125 MiB); F24 measured
   verify -deep at 1.79 GiB and a maintenance pass at 1.29 GiB for 10^6 objects. Bounded-memory marking
   (F24-I003) and pass admission against GOMEMLIMIT (F24-I004) should be designed together with any remote
   prefetch depth.
3. **Leftover state after interrupted work.** F23-H15 multipart orphans (F24-007), tmp files (F24-008) and the
   reserve-0 wedge (F24-003) are all cleanup or reserve questions; one sweep at open plus a small internal
   metadata reserve (F24-I008) would cover them. F23's P3 would add a new kind of leftover.
4. **When damage is found.** F22 keeps verification re-reads by design (F22-008), F23 made verify -deep 3.4x
   faster over the network, and F24-009 shows a scheduled pass can take up to 8 passes to see damage an
   explicit pass sees at once. Detection latency, verify cost and remote cost are one trade-off for the
   integrator to state (HOLD in [DECISIONS.md](DECISIONS.md)).
5. **Compatibility gaps can be destructive.** F23-013 was filed as a compatibility nuisance; under history
   pruning it is permanent data loss. F24 checked only `versionId`; other S3 query parameters that serve
   may accept and ignore were not audited, and deserve the same question before they are called harmless.

## Handoffs

Open rows for future development, most urgent first. Detail and next experiments are in each HANDOFF.tsv.

| rank | row | to | item |
|---|---|---|---|
| 1 | [F24-H01](HANDOFF.tsv) | integrator | F24-001 refusal, then Q1 root and both authority lanes on the integration head; real SDK replay |
| 2 | F24-H02 | future DF candidate | bounded maintenance/verify memory (F24-002) |
| 3 | F24-H03, F23-H02 | future qualified run | replication fault lane and stream window (NOT RUN in F24) |
| 4 | F24-H04, F22-H06 | future qualified run | real power loss, media and provider consistency (F24 ran a persistence-subset model only) |
| 5 | F24-H05, F22-I001 | future DF candidate | recovery architecture: single durable step, incremental checkpoint, scoped verify (policy) |
| 6 | F24-H06 | integrator | small operability fixes (F24-003..008) |
| 7 | F24-H07, F23-H05, F23-H08 | future qualified run | cache poisoning under deep-verify prefetch, takeover concurrency, slow clients, foreground head-of-line |
| 8 | F23-H01 | future qualified run | P3 crash states under the F24 cut lanes |
| 9 | F24-H08 | all future audits | f24c ledger oracle, f24cut, f24net, fault_matrix.py; choose mutant positions per region (F24-012) |

Real-world validation that none of the three audits did: real power loss on real devices and controller
caches, real object-storage providers (consistency, throttling, TLS), WAN loss, cgroup memory limits, real
S3 SDK replay, and stores above 10^6 objects.
