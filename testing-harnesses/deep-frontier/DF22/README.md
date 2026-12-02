# DF22 · Remote pack bodies and network-aware replication

**Verdict: DF22_EFFECTIVE**, with one limit: there was no real cloud
endpoint, so real-cloud validation was NOT RUN. Cold pack bodies can now
live in an S3-compatible bucket. Their index stays local, so opening the
store makes no remote request. Reads use a validated, coalescing, prefetching
ranged-GET path. Recursive replication now uses native batches by default.
All results come from a local S3-compatible endpoint (an in-process ZeroS3
server) behind a simulated network ([method](METHOD.md)).
[Reproduce](REPRODUCE.md) · [Raw](raw/) · `python3 -I summarize.py raw/*.jsonl`

## Engine changes (section 13g, `zeros3 remote init|offload|recall|collect|status`)

- **Offload.** Each cold pack is uploaded as one immutable object, or with
  others in a bundle. The object is read back and its SHA-256 checked (never
  the ETag). A sidecar `<id>.remote` is written durably. Only then is a sparse
  stub (pack size, index and footer, `ZSRB` magic) renamed over the pack.
- **Fencing and metadata.** Feature `remotepack` keeps older binaries out of
  the store. Packs holding live manifests stay local.
- **Bundles.** Packs under 1 MiB are bundled (up to 8 MiB) only with packs
  that have the same owning roots, i.e. the same prune cohort.
- **Reads.** `openPack` replaces `os.Open` at every pack-read site. The remote
  body is read through a page cache (16 KiB pages, 64 MiB), one ranged GET per
  run of missing pages. Each response is checked for status, exact
  Content-Range, length and recorded size.
- **Read-ahead.** A GET's manifest reader prefetches the remote ranges 4 MiB
  ahead, merging gaps under 256 KiB, with fan-out 8. Pages are published as
  they arrive. Every record is still SHA-256 verified.
- **Deletion.** Remote bytes are never deleted immediately. A retired stub
  retires its sidecar, and `collect` deletes an object only after a grace
  period, only when no live sidecar names it, and only under this store's id.
  It fails closed on any unreadable sidecar.
- **Replication.** `replicate -recursive -protocol3` is now on by default
  (`=false` opts out). A failed batch window is replicated again object by
  object.

**Reused, not rebuilt:** the bulk-v2 and native-batch/stream protocol, the
M8H workers, FB-16 projections, authority closure, and the DF21 locator runs
(the stubs keep their pack bindings unchanged).

## Remote open (400 offloaded packs, [open.jsonl](raw/open.jsonl))

| RTT | Local packs | Stubs: time / requests | Naive remote index: time / requests / bytes |
| --- | ---: | ---: | ---: |
| 0 ms | 6.6 ms | 11.0 ms / 0 | 0.98 s / 800 / 11.7 MB |
| 50 ms | 6.6 ms | 15.5 ms / 0 | 11.5 s / 800 / 11.7 MB |

Open cost does not depend on the remote store: the DF21 locator still opens
its runs locally. Stubs used 3.3 MB of disk for 123 MB of remote packs. The
34M-record open was not rerun because it makes no remote request (NOT RUN).

## Remote reads (authentic DF20 histories, cold cache, [reads.jsonl](raw/reads.jsonl))

| Held-out, 50 ms / 100 Mbit | Naive (one exact GET per pread) | DF22 default |
| --- | ---: | ---: |
| Whole object: GETs / p50 / p99 | 9.0 / 580 / 1120 ms | **2.06** / 606 / **970** ms |
| 1 MiB range: GETs / p50 / p99 | 1.23 / 184 / 382 ms | **0.87 / 118 / 214** ms |
| 4 KiB range: overfetch / p50 | 45.9× / 73 ms | 45.4× / 74 ms |

On the dev histories at 50 ms / 1 Gbit, whole objects took 215 vs 438 ms p50,
310 vs 882 ms p99, and ran at 47 vs 20 MB/s; 1 MiB p99 was 105 vs 520 ms.
Tuning was done on the dev set, then frozen. 16 KiB pages beat 64 KiB: 4 KiB
overfetch fell from 30× to 23×. A 4 MiB read-ahead beat 16 MiB: whole p50 729
vs 915 ms. Gap 256 KiB took 1 MiB ranges from 1.47 to 1.12 GETs. Fan-out 2–16
made no difference on a 100 Mbit link.

## Remote object sizing and pruning ([sizing.jsonl](raw/sizing.jsonl))

Synthetic history (64 packs, 56 under 1 MiB). Remote objects, and dead bytes
relative to live after prune and collect:

| Policy | Objects | Keep last 2 | Delete half the keys |
| --- | ---: | ---: | ---: |
| Separate | 64 | 1.000 | 1.000 |
| Cohort bundles, 8 MiB (default) | 28 | 1.000 | 1.000 |
| Arrival-time bundles (control) | 12 | 1.006 | **1.478** |

Grouping by arrival time alone repeats DF21's consolidation failure, so
bundles now form only within one cohort. Offload costs 2.0× the pack bytes in
transfer (upload plus read-back verification). The authentic histories had
no sub-MiB arrival packs under plain PUT ingest.

## Replication lanes (400 objects, 20 / 50 ms RTT, [repl.jsonl](raw/repl.jsonl))

| Scenario | Per-object (M8C) | Native batches (default) | FB-16 projection, warm |
| --- | ---: | ---: | ---: |
| Empty destination | 61.0 / 133.0 s, 2403 req | **5.1 / 5.5 s**, 15 req | 5.3 / 5.8 s, 29 req |
| Identical | 17.6 / 41.9 s, 803 req | 0.20 / 0.35 s, 5 req | **0.02 / 0.05 s**, 2 req |
| One changed | 17.8 / 42.1 s, 807 req | **0.34 / 0.62 s**, 9 req | 0.41 / 0.89 s, 23 req |

All lanes uploaded identical payload bytes. At 4,000 objects (20 ms)
projections win: identical 22 ms vs 1.17 s, one change 0.41 vs 1.33 s, 5%
changed 7.4 vs 9.6 s. The break-even point is between 400 and 4,000 objects.
Projections stay explicit: servers must opt in with `-namespace-projection`.

## Correctness and qualification ([qualification.txt](raw/qualification.txt))

Tested and passing:

- **Ranged reads:** endpoints that ignore Range, return a wrong
  Content-Range, a long body or 416 fail closed. Short bodies, 429 and 5xx
  are retried. Corrupt bytes fail record verification.
- **Crashes:** a process-kill hook after upload, after verification, after
  the sidecar and mid-bundle leaves readable data and collectable orphans.
- **Multipart:** an interrupted upload is aborted by `collect`.
- **Lifecycle:** recall, retirement through GC, no credentials (open works,
  reads fail), and per-object fallback.
- **Fuzz** on Content-Range and sidecars (60 s each).
- **Race** on the remote, pack, tier, locator and replication paths: 0 data
  races. `TestFB08NativeWireSelection` fails under `-race`, identically at the
  pre-DF22 baseline (a timing assertion).
- **Static checks:** vet and the stdlib-only single-file build pass.
- **Full root suite at a4fdabf:** 1,822 PASS, 219 SKIP, 0 FAIL. It was run in
  two resumed segments.

NOT RUN: real S3 or other providers, power loss, packet loss or jitter,
hardware media, and the 34M-record remote open.

## Limits and DF23 handoffs

- On a saturated 100 Mbit link, read-ahead raises whole-object p50 by 4–10%
  while cutting GETs 4–7×. Adapting the window to measured bandwidth is open.
- 4 KiB reads fetch whole records (23–46× overfetch). Only restartable
  (codec-2) records avoid this; blocked records for cold data are a DF23
  candidate.
- Offload is an offline, exclusive command. Rebalance does not yet offload
  automatically.
- The page cache is in memory only; a local disk cache is open.
