# F24 reconciliation

Written at close from the receipts; the ranking in section 5 is the order the lanes actually followed (see the
STATE.md history in `git log -- testing-harnesses/audits/F24/STATE.md`).

## 1. Pins and build identity

| item | value |
|---|---|
| Primary baseline | DF49 close `a43758fb9a605e0da132f2e5d9fc9589ea12a7dc` (DF49_PARTIAL; root-qualify and authority PASS at the close) |
| Tested engine source | the same commit, `zeros3.go` sha256 `125c8761766169172da147656111cc47c64c3e6259f72a2c33b3267d2d2d8f5f` (detached worktree, clean) |
| Engine binary under test | `zeros3-df49`, sha256 prefix `206373065211bf4a`, go1.27.0 |
| Older readers (H5, compat) | `zeros3-df48` from DF48 close `3ab035dd` (sha256 prefix `866c5d0830c8968d`); `zeros3-df39` from `a87a40f2` (`734efc17840e5c56`) |
| Patched build (F24-001) | a43758fb + `patches/F24-001-versionid-refusal.patch` (2 files, +103/-40, source-map lines shifted by `patches/tocshift.py`) |
| Toolchain | `go.mod` pins `go 1.27.0`; the host Go is go1.24.7, so `GOTOOLCHAIN=auto` downloaded go1.27.0 from the Go module proxy at 2026-12-07T11:33:32Z (module cache directory time). Harness tools (`code/f24c`, `f24cut`, `f24net`) are separate modules built with the host go1.24.7. A go1.25.0 toolchain was also auto-downloaded at 12:22:28Z when a go command ran inside `testing-harnesses/` (its own `go.mod` says 1.25.0); it built nothing used here. |
| Audit branch | claim `7fedacf7` on `audit/df-f7-f14`, parent F23 close `9dfe9ab3` (COMPLETE) |
| research/next | `e75e0892` at claim (DF50 active, engine `718cbe01...`, provisional); DF50 closed during this run at `75e1846b45c43710ab76a4e6e11c025f3983cb66` (DF50_PARTIAL, `zeros3.go` sha256 prefix `de677b0eb3ea112c`). Only F24-001 was rechecked on it (reproduces; raw/vidprune/vidprune-df50-75e1846b.txt); the fault lanes stay matched on a43758fb |
| main | `2ac9caba60cc050a595cefef7b791aa718803c0e` (reference only; checked unchanged at close) |

Matched comparison: every lane, the holdout and every mutant ran on the a43758fb build; nothing chased DF50.

## 2. Changes since the F22/F23 pin that bear on recovery

DF48 (3ab035dd, the F22/F23 pin) to DF49 (a43758fb): incremental maintenance. `maintRunner.passWith(ctx,
scheduled)` lets a scheduled pass reuse the mark memo (graph delta marks, audit rotated over
`markMemoRotation = 8` passes) while an explicit pass (`POST /_zeros3/v1/maintenance`, CLI) marks fully.
Unchanged in kind and re-exercised here: journal frames with CRC32C and the ack watermark
(`appendFrames` write, `syncFile`, `advanceWatermark`, then acknowledge), DF40 sealed history, the v4
namespace checkpoint, DF38 managed remote registry/backups/takeover, the free-space gate (`spaceGate.admit`,
default 4 MiB floor) and the pack retire set.

## 3. Dispositions of earlier audit and DF items

| item | disposition on a43758fb | evidence |
|---|---|---|
| F8-001 / F14-001 collect fails closed on ambiguous authority | holds on the real binary over signed HTTP: registry garbage, registry missing, root corrupt and wrong repository refuse with "nothing deleted"; mutant M4 (digest guard removed) deletes payload, so the lane would catch a regression | raw/d3f/faults.matrix.jsonl; raw/holdout/h6/m4/ |
| F8-002 unmanaged copies | resolved for managed backups (DF38); unmanaged filesystem copies remain unprotected by design, not retested | - |
| F7/F11 qualification | not re-run (integrator's gate); targeted, authority, race, vet, fuzz run where this audit touches code | raw/tests/, raw/holdout/h7/ |
| FB journal / ack watermark | holds: torn tails quarantined only when provably unacknowledged; lazy mode refuses after a host restart (F24-010); sync mode opens | raw/d1b/, raw/d1p/, raw/d1s-*/ |
| DF26 resource bounds | disk floor holds; descriptor and memory limits give explicit failures, no wrong bytes (F24-002, F24-005, F24-013) | raw/d4/, raw/d4l/, raw/d7/ |
| DF31/37 online maintenance | online kill, EIO and ENOSPC cuts: 0 unsafe | raw/d2b/ |
| DF38 managed backups (subprocess cuts and ENOSPC were open) | now covered: create/release/takeover/offload/recall/collect subprocess cuts at barrier and socket points, lost acknowledgements, disk full (H4) and concurrent loops (H3b): 0 unsafe; one idempotence wart (F24-006) | raw/d3/, raw/d3f/, raw/holdout/h3,h4 |
| DF39 claim leak / orphan bodies | aborted multipart and PUT leave no claims or tmp files (fds back to 13); revived orphan body records not separately targeted | raw/d4l/limits.matrix.jsonl case aborts |
| DF40 sealed history | seal/unseal cut lanes and sealed-segment damage (flip, truncate, missing segment/descriptor/dir) refuse explicitly | raw/d1/seal*, unseal*, raw/d1t/, raw/d1b hist-* |
| DF41 shared-format open race | first use of a feature with concurrent read-only openers and older-binary refusal: clean | raw/d1c/compat.matrix.jsonl |
| DF45 semantic cache guard | not targeted (cache poisoning NOT RUN) | - |
| DF46/47 copy and live-cover repair | copies are in every workload mix (copy:6); no targeted repair lane | workload mixes in code/ |
| DF48 mark memo and damage rotation | explicit passes detect at once; scheduled passes take up to 8 passes and reclaim unrelated garbage first (F24-009); M5 shows the lane would catch an explicit pass that reused the memo | raw/d2d/, raw/holdout/h6/m5/ |
| F23-013 versionId | reproduced on a43758fb and re-rated HIGH as F24-001 (permanent current-object loss under pruning) | raw/vid49.txt, raw/vidprune/ |

## 4. F22 and F23 handoff rows

| row | F24 action | outcome |
|---|---|---|
| F23-H13 versionId | reproduced, extended to pruning, patched | F24-001 HIGH; real SDK replay NOT RUN (boto3 not installed) |
| F23-H01 pipelined offload (P3) crash states | P3 is not in the baseline, so only the incumbent offload was cut | incumbent: 0 unsafe; P3 NOT RUN |
| F23-H02 replication stream window | NOT RUN (`replicate` exists; no lane built) | exclusion |
| F23-H03 remote retry boundaries | endpoint 500/503/drop/truncate/bad range/ignore range/missing/corrupt on reads: explicit errors, no wrong bytes | goroutine/fd counts after storms, Retry-After and slow-loris NOT RUN |
| F23-H04 recall publication boundary | recall cut lanes (barrier and socket) and recall under faults on a full disk: stub and sidecar intact, no partial pack adopted | raw/d3/recall-*, raw/holdout/h4 |
| F23-H05 deep-verify prefetch cache poisoning | NOT RUN | exclusion |
| F23-H06 resource boundaries | disk-full with remote faults (H4), fd and memory limits (D4) | F24-005, F24-013 |
| F23-H07 release/collect race, create with offloaded packs | H3b concurrent loops; create on an offloaded store in D3 | explicit lock refusals; takeover concurrency NOT RUN |
| F23-H08 foreground head-of-line | NOT RUN (performance, outside this question) | exclusion |
| F23-H15 orphan multipart uploads | mpu and mpu2 cut lanes | F24-007 (persist until collect) |
| F22-H05 publication cuts per barrier | D1 kill/errno lanes over the barrier set | 0 unsafe |
| F22-H06 power-loss durability | conservative persistence-subset model (images A/B/C from strace sync sizes) | 0 unsafe; real device NOT RUN |
| F22-H07 resource failures | real ENOSPC on a private 64 MiB tmpfs (unshare -m), not injected | F24-003, F24-004, F24-008 |
| F22-H08 open/replay cost | measured to 10^6 objects | RECOVERY_COST.tsv, F24-011 |
| F22-H09 churn read_bytes anomaly | not reproduced; not pursued | NOT RUN |
| F22-H10 reproducer paths | reused the lane and barrier conventions | - |

## 5. Ranked hypotheses (order followed) and result

1. A crash between journal write, fsync and watermark loses or invents an acknowledged write (D1). Refuted on 590 rows plus the power model.
2. Online maintenance under kill/EIO/ENOSPC removes reachable bytes (D2). Refuted (66 rows); damage-timing difference confirmed (F24-009).
3. A remote cut or lost acknowledgement makes collect delete protected payload (D3). Refuted (117 rows).
4. Disk/fd/memory exhaustion produces false success or leaked state (D4). No false success; reporting and cleanup warts (F24-003..008, F24-013).
5. Recovery cost grows superlinearly (D7). Linear to 10^6; memory is the binding cost (F24-002, F24-011).
6. F23-013 is only a compatibility nuisance. Refuted: destructive (F24-001).

## 6. Cost map (10^6 small objects, warm cache)

Open with checkpoint 0.29 s / 79 MiB; without 1.3-1.6 s / 550-570 MiB; verify 6.4 s / 1.15 GiB; verify -deep
9.1 s / 1.79 GiB; offline gc 7.4 s / 1.11 GiB; online gc pass 8.6-11.8 s / 1.25-1.32 GiB. Full rows in
RECOVERY_COST.tsv.
