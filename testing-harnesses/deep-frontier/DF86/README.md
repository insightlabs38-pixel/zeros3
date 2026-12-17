# DF86 · Sync and replication execution: windowed directory sync, overlapped replication windows

**Baseline:** research/next 1e8387833. **Tested engine:** zeros3.go of 8d5adc2d. **Host:** 4 vCPU, 16 GiB, Go 1.27.0.
**Lab:** code/lab.sh runs two real signed `zeros3 serve` endpoints on loopback, each behind the DF80 netproxy shaper. Regimes are unshaped, 20 ms/1000 Mbit and 50 ms/100 Mbit. Lanes: directory sync (synclane.sh: fresh, identical, 1% and 5% of files edited), release history (histlane.sh), `replicate -recursive` (repl.sh) and an ordinary-PUT control with 8 concurrent PUTs (putlane.sh). code/s3tool checks every step byte-for-byte (keys, sizes, SHA-256; content type and metadata for replicas). No check failed.
**Data, chosen before tuning:** dev GOROOT/src/crypto (1117 files), python3.11→3.12, Go tool binaries (100 MB), GOROOT/src (10.7k objects); holdout GOROOT/src/runtime (1073 files), python3.12→3.13, /usr/share (19.7k objects, 360 MB). Raw data: raw/dev.*, raw/holdout.*, raw/put-control.jsonl (medians via code/agg.py), raw/prof.txt, raw/regression.tsv.

## Cost map (raw/dev.tsv, raw/prof.txt)
- **Directory sync** ran `syncFile` serially: info, HEAD, negotiate, upload and v1 commit per file, about 4 RTT and 1 ms of client CPU even for an unchanged file. Python history at 50 ms took 338 s against a 4.3 s wire floor. The runtime tree identical at 20 ms took 92 s, where plain concurrent PUTs take 2.9 s.
- **Native namespace replication** was already batched (1000 objects/window), but each window's describes, negotiate, relay and commit ran strictly in sequence. GOROOT/src identical at 20 ms took 2.96 s.
- **After the change**, an identical replication rerun is bound by destination commit CPU. 63% of it is the per-commit re-read and SHA-256/MD5 of every referenced chunk, and 20% is journal syscalls. That is integrity and durability work and was left alone (IDEAS.md).

## Change (zeros3.go: syncDirectory → syncDirectoryWindows/planDirSyncWindow/runDirSyncWindow; replicateNativeNamespace → planNativeReplWindow/runNativeReplWindow)
1. **Windowed directory sync**, used when the endpoint advertises native batches and bulk transport.
   - Windows hold up to the peer's batch limit (≤1000 files) or 64 MiB. Three stages run joined by unbuffered hand-offs: parallel CDC scan; one batched describe (the HEAD precondition) plus a bulk negotiate; shared bulk frames plus one v3 commit.
   - Each file keeps syncFile's contract: stat before its scan, its precondition, re-read and re-hash of every chunk it supplies (a changed file fails alone, and a shared chunk is read from the next holder), the test hook, a fresh stat before commit, and its own commit status with syncFile's exact error text.
   - Stats are credited exactly as sequential syncs report them. At most 3 windows are alive and file descriptors stay ≤ GOMAXPROCS+4. Files over 1 GiB, older peers, and any window whose shared describe, negotiate, upload or commit fails fall back to per-file `syncFile`.
2. **Overlapped replication windows.** Window N+1 is described (both sides concurrently) and negotiated while window N relays and commits.
   - Commits stay in listing order, and a chunk window N delivered is neither resent nor double-counted. Failures fall back one object at a time and a size rejection halves the window, as before. Overlapping same-endpoint, same-bucket namespaces stay sequential.

## Holdout results (raw/holdout.tsv: wall s, medians of 2 interleaved runs; base 1 run for sync at 20 ms; A/A copy of the candidate within 5%)
| lane | regime | base | DF86 | 8×PUT |
|---|---|---|---|---|
| runtime sync fresh / identical / 5% | 20 ms | 117.1 / 92.3 / 92.7 | 0.59 / 0.25 / 0.28 | 2.93 / 2.90 / – |
| runtime sync identical | unshaped | 2.17 (4292 req) | 0.14 (7 req) | 0.26 |
| python 3.13 step of 3.12→3.13 | unshaped / 20 ms | 5.10 / 128.6 | 0.66 / 0.97 | 0.74 / 3.60 |
| python 3.13 step | 50 ms/100 Mbit | – | 4.73 (wire floor 4.0) | 10.39 |
| /usr/share replicate identical | 20 / 50 ms | 4.94 / 10.76 | 3.10 / 5.74 | – |
| /usr/share replicate 1% / 5% | 50 ms | 13.17 / 14.61 | 7.84 / 9.08 | – |
| /usr/share replicate fresh | 20 / 50 ms | 10.76 / 48.91 | 9.17 / 44.88 | – |

- Wire bytes are equal or lower everywhere.
- Runtime fresh: client CPU 1.25 → 0.10 s and server CPU 2.3 → 0.4 s. Client RSS rises 4–7 MiB for sync (27 → 34 MiB) and about 5 MiB for replication.
- Unshaped replication gains 13–25%, but that lane is commit-CPU-bound and noisy (A/A fresh 5.33 vs 6.06 s).
- Limits: planning overlaps the previous window's commit, so uploaded chunks wait up to one more window before a commit references them; `-authority` namespaces stay per-object; identical reruns still republish every object (ADR-POL-01).

## Qualification
- **New tests (zeros3_df86_test.go):** windowed vs per-file stats, content and request counts (cross-file duplicates, rerun); a mutated file whose chunk another file shares; exact per-file error text; fallback after each failed shared request and under a persistent commit failure; cross-window reuse and the solo path; replication overlap vs sequential stats under a forced negotiate-before-delivery interleaving; per-stage window failure fallback.
- **Affected subsystems:** dir sync, sync, replicate, namespace, fork, FB02/FB08/FB16, GF6, DF22 window, M8, repair and DF45/DF50, 349 tests (raw/regression.tsv). Native: 344 pass, 5 skip. `ZEROS3_G1_RETIRE_ALL=1`: 344 pass, 5 skip. Targeted `-race` on DF86 tests passes; gofmt, vet and toc_check pass. The source map and `rgProducerSource` were regenerated (producer sums unchanged).
- **Integrated with DF87** (b51a46e77; raw/validation.txt, raw/integration.jsonl, raw/integration-regression.tsv). Interaction check: sync, replication, then plain and deep verify of both stores, all ok. The integrated binary matches DF86's holdout timings, and DF87's deep verify of the DF86 replica takes 1.21 → 1.04 s and 3.2 → 2.4 CPU-s.
- Combined regression (547 tests): native 526 pass / 21 skip; retire-all 518/21 plus the 8 failures already present on the pin. validate.sh fast and authority each ran once and each had one failure that does not reproduce (TestDF55ScanBudgetBounded, TestDF23DiskCacheRestart): timing races in remote code neither batch changed, with 0 of 690 targeted reruns failing on either tree. See raw/validation.txt.
