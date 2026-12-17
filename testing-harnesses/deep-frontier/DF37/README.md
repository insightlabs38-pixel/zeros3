# DF37 · Continuous maintenance: online segment rotation and backlog continuation

**Verdict: DF37_PARTIAL.** Online placement can now reach the storage state of an exclusive maintenance window,
and the background runner drains its own backlog in minutes instead of one interval per budget slice. On the DF31
service lane the online store ends at **26.1 MB**, against 46.8 MB before (runner-off) and 25.7 MB for the
exclusive window, and it drains in **0.50x** the time, with 0 failed requests. On the authentic holdout (H1) it ends
at 0.27x the incumbent and below the exclusive window. The frozen rules did not all pass: R3/R5 fail on H1, where
the incumbent does no work at all. R2/R4 fail on the control H2, whose 4.14 MB debt sits just under the 4 MiB
rotation floor. Engine `zeros3.go` sha256 `24a0756a…`, tested at `d168103a`.
[Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Ledger](LEDGER.md) · [Ideas](IDEAS.md) · [Reproduce](REPRODUCE.md)

## Engine changes (no format, journal, authority or remote-contract change)
1. **Online rotation of the active segment** (`segMgr.rotate`, `maintRotate`). After a placement pass, if the
   active segment holds enough records that the tier policy wants out of hot, it is sealed into an ordinary pack.
   The threshold is >= 4 MiB when the segment is unchanged since the last pass, or half a roll size (16 MiB) while
   it grows, and always >= 1/4 of the segment. The next pass places that pack. The rotation queues like a commit
   and runs alone under batch leadership. Writers continue on a fresh segment, and the seal is the existing roll
   seal: verified, hard-link publication, locator swap. The rotating pass never judges records written after its
   mark. It only runs with `-maintenance-placement`.
2. **Backlog continuation** (`maintRunner`, `MaintReport.continuation`). A pass that made progress and left
   budgeted work (packs deferred, placement pending, offload pending, a rotated segment) is followed by another
   after max(1 s, pass time x (100-duty)/duty), with 50% duty when none is set, never later than the interval.
   Passes that were deferred, failed or found nothing are not continued, so a blocked state cannot spin.
   `GET /_zeros3/v1/maintenance` reports `continued` and `continue_at`. A growing segment gets one re-check.
3. Dot **MA19-002** (one locator walk in `classifyPack`) and **MA17-007** (allocation-free sealed-pack key in the
   mark), both exact. New report fields: `active_eligible_bytes`, `rotated_bytes`, `rotate_waiting`, `remote_us`.

## Results (signed S3, 4 readers + 1 writer, remote = local S3 at 20 ms / 200 Mbit; raw/)
| lane (median) | final store | drain wall | passes | GET p99 during | failed | remote objects |
|---|---:|---:|---:|---:|---:|---:|
| dev DF36 engine online-quiet (phase A) | 47.8 MB | 38.9 s | 10 | 9.7 ms | 0 | 9 |
| dev exclusive window (DF36 engine) | 25.7 MB | 25.9 s | – | (down 25.9 s) | 3,424 | 3 |
| dev runner-off (15 s interval) | 46.8 MB | 135.0 s | 10 | 2.3 ms | 0 | 9 |
| **dev runner (DF37)** | **26.1 MB** | **67.5 s** | 10 | 3.3 ms | 0 | 9 |
| dev online-quiet (DF37, passes back to back) | 22.3 MB | 42.6 s | 10 | 19.2 ms | 0 | 9 |
| H1 holdout runner-off / runner / exclusive | 7.26 / **1.95** / 4.04 MB | 0.2 / 15.0* s | 1 / 4 | 36.8 / 1.0 ms | 0 / 0 / 912 | 0 / 1 / 1 |
| H2 control runner-off / runner / exclusive | 8.81 / 8.78 / 4.65 MB | 0.1 / 0.1 s | 1 / 1 | 8.1 / 84.3 ms† | 0 / 0 / 685 | 0 / 0 / 1 |

\* H1: the last working pass ends at ~5 s; the 15 s is the confirming pass at the next tick (labeled post-holdout).
† H2 windows are 0.1 s long (70-200 GETs): R4 there compares tails of a handful of samples.
Per-pass O(packs) work was measured and is not the bottleneck here: classify 1.4-11 ms and scan 1-25 ms for ~71
packs, against 3-7 s passes dominated by carry/compression and 0.4-1.0 s of remote step (IDEAS I1/I2).

## Frozen holdout (FROZEN.md, applied once; raw/holdout-rules.txt)
R1 exactness PASS (both inputs; every read checked, deep verify after each lane). R6 remote hygiene PASS.
R2 storage: H1 PASS (0.48x exclusive, 0.27x incumbent); H2 FAIL (debt 4.14 MB < 4 MiB floor; exclusive also
compresses raw hot segment data, which online maintenance does only with `-maintenance-recompress-raw`).
R3 drain: H1 FAIL as written (incumbent: 1 pass that sees nothing; candidate does the work in ~5 s plus a tick).
R4 foreground: H1 PASS; H2 FAIL (0.1 s windows). R5 work: H1 FAIL as written (incumbent wrote 0 bytes); H2 PASS.

## Negative and bounded findings
- Under a continuous writer with passes back to back, the first prototype rotated every pass (61 remote objects).
  The growth-aware threshold replaced it; the lane still never "converges" because overwrites keep creating history.
  Each pass rewrites a small hot keep pack (IDEAS I4).
- Cross-pass bundling (H4) would not reduce objects: each pass's carry already forms >= 1 MiB packs that offload
  alone. Loose chunks: none arise from default ingest on any lane (H5). Neither was built.
- F8-002 (store-copy retention) is untouched and still needs an owner decision. No deletion or retention change.

## Qualification (raw/qualification.txt)
Strict Q1 root suite PASS on test binary `048fe19f…` (production `b4bb983f…`): 2,186 tests, 1,942 pass, 244 policy
skips, 0 failing. That is +12 DF37 tests vs DF36, none removed, no PASS->SKIP. One acknowledged prior failure:
`TestP3_RealKillDuringMaintenance`, a load-sensitive kill calibration, the same on the DF36 binary
(raw/p3_realkill_flake.txt). Costs and baseline refreshed. Race, fuzz, mutants, build and old-reader: see
raw/qualification.txt. Limits: one 4-vCPU host, in-process client and remote, simulated WAN, no power loss, no real provider.
