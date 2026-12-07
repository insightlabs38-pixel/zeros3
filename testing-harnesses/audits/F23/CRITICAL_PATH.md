# F23 critical paths

Pin 3ab035dd (DF48 close). Evidence labels: MEASURED (proxy trace or receipt in raw/), MODEL (arithmetic
from measured depth and bytes; never a measurement), HYPOTHESIS (unconfirmed mechanism).

## Method

- Depth: `code/rounds.py`. A request's round is 1 + the highest round of any request of the same
  operation that finished before it started; the command's depth is its highest round. One lifecycle
  command is one operation. Depth equal to the request count means no two requests overlapped.
- MODEL time: `est = depth x (RTT + jitter/2) + up_bytes/BW_up + down_bytes/BW_down` (code/econ.py). It
  ignores server time, local CPU and the proxy's store-and-forward; measured/est in TRANSFER_ECONOMICS.tsv
  shows how much of a command it explains.
- Facility calibration (MEASURED, raw/calib/CALIBRATION.tsv): at r80 (80 ms, 100/100 Mbit) 20 small GETs
  p50 82.6 ms; one 32 MiB GET 3.50 s (76.7 Mbit/s); four concurrent 8 MiB GETs 2.77 s (96.9 Mbit/s); one
  32 MiB PUT 3.07 s. Unshaped, one 32 MiB GET takes 0.48 s (loopback serve), and the proxy forwards a
  body only after it has it, so a single stream pays that server time on top of the link: about 0.12 s
  per 8 MiB window. A real network would overlap part of it.

## Lifecycle commands at r80 (holdout rep 1; 37.4 MB remote in 5 packs, 112 MB logical)

| path | INC requests / depth | INC s (est) | CAND requests / depth | CAND s (est) | what is serial |
|---|---|---|---|---|---|
| recall | 1,144 / 1,144 | 100.9 (94.5) | 7 / 7 | 6.43 (3.55) | INC: 32 KiB uncached reads, one GET each, one after another. CAND: one 8 MiB window per GET, next window fetched while the current one is consumed |
| restore -mode local | 1,144 / 1,144 | 101.9 (94.5) | 7 / 7 | 7.48 (3.55) | same scan as recall plus local writes |
| verify -deep | 1,060 / 312 | 31.5 (30.6) | 26 / 13 | 9.27 (7.07) | INC: header pass re-reads every pack in 32 KiB GETs; chunk pass one GET per chunk, 8 wide. CAND: forward header stream + planned chunk lookahead; two passes still move 2.0x the remote bytes |
| tier move | 38 / 38 | 9.08 (6.03) | 7 / 7 | 7.06 (3.55) | per-pack scan then local rewrite |
| scrub | 41 / 22 | 6.20 (4.76) | 10 / 6 | 4.42 (3.48) | per-pack scan |
| offload | 23 / 22 | 9.40 (7.77) | 23 / 16 | 8.21 (7.29) | per pack: multipart upload, HEAD, full readback, sidecar, stub; P3 overlaps the next pack's upload with this pack's readback |
| backup create | 9 / 6 | 3.89 (3.47) | 9 / 6 | 3.93 (3.47) | server-side copies plus registry writes; near the model already |

MEASURED: requests, depth, wall. MODEL: est. The INC scan paths sit at 1.03-1.08x of the model: they are
purely RTT-bound, so each 32 KiB read costs one round trip and nothing else matters.

CAND recall residual (6.43 s vs 3.55 s MODEL). HYPOTHESIS, consistent with the code and trace but not
isolated: (a) the facility's store-and-forward, about 0.12 s per window (0.8 s); (b) pack boundaries: the
next pack's first window is requested only when the consumer opens that pack, after it has processed the
last window of the previous one, so local work (3.1 s CPU over the command) and the link do not overlap
there. I001 (two windows deep, open the next pack early) targets (b); its dev prototype was PROMISING.

## Floors and where each path stands at r80

| path | MODEL floor | measured INC -> CAND | remaining lever |
|---|---|---|---|
| recall / restore | 3.0 s bytes + 1 RTT per pack | 101 s -> 6.4 / 7.5 s | I001 / I009 overlap at pack boundaries; I003 BDP-sized windows on fatter links |
| verify -deep | 2 passes x 3.0 s; 1 pass with I002 | 31.5 s -> 9.3 s | I002 single pass halves bytes |
| offload | up 3.0 s + readback 3.0 s; overlap with full duplex | 9.4 s -> 8.2 s (P3 opt-in) | P3 default-on after F24 crash review; I008 online |
| backup create | 3.47 s | 3.89 s | none worth it here |
| cold sparse 4 KiB GET | 1 RTT | p50 87 ms | at floor |
| replication protocol3 | link floor | within 1.16x (dev) | I006 for interrupted batches only |

## Dependency lane: delta representations read remotely (raw/dl, code/dl.sh)

An ELF (bin/link, 6.2 -> 7.3 MB) and a source tar (8.8 -> 15.3 MB), two versions each, tiered cold,
offloaded and managed, read cold through `zeros3 serve` at r80, one read at a time with 400 ms gaps.
The historical version is made current with the native `zeros3 restore` (metadata only, 0 remote
requests) because serve has no versionId reads. Three stores: no optimize; `authority optimize` with the
default profile (it made the old tar a local delta against the new one); `-archive` profile (both old
versions become deltas against the new ones). All reads exact (MEASURED).

| store | read | requests | depth per object | slowest object | remote bytes |
|---|---|---|---|---|---|
| none | history whole | 5 | 1, 1 | 0.37 s | 2.97 MB |
| default | history whole | 60 | 1, 56 | 4.85 s | 3.43 MB |
| archive | history whole | 175 | 38, 104 | 9.22 s | 5.59 MB |
| none / default / archive | history 4 KiB sparse x30 | 28 / 35 / 107 | p50 1 / 1 / 3, max 1 / 3 / 8 | p99 97 / 269 / 707 ms | 0.80 / 0.95 / 3.13 MB |
| none / default / archive | current whole | 9 / 52 / 121 | 3 / 30 / 30 | 0.43 / 2.60 / 2.60 s | 3.82 / 3.64 / 3.62 MB |

- A delta read walks its base and delta records one dependent request at a time: 104 rounds for one
  6.2 MB object at 80 ms is 8.3 s of RTT alone (MODEL), which is the measured 9.2 s.
- The current version, which is the base and was not itself re-encoded as a delta, also went from 3 to
  30 rounds (0.43 -> 2.60 s) after either optimize run. MEASURED; mechanism HYPOTHESIS (the base's
  records are read one by one instead of through the coalesced packed-run path).
- The optimizer priced these choices with its local cost model: planned `whole_us` 71-91 ms and
  `cold_4k_us` 1.3-2.5 ms versus 53 ms / 1.3 ms for the chunked layout (raw/dl/*/optimize.out). Remote,
  the same choice costs 13-25x on the slowest whole read and 2.8-7.3x on 4 KiB p99. The archive profile
  says reads may be slower; the default profile's read gate does not see the network at all.
- It saved remote storage: 6.73 MB -> 6.17 MB (default) and 5.79 MB (archive) for the four versions.
- CAND (P1+P2+P3) does not change these paths (identical requests and depth): they are serve reads, not scans.

## Paths not measured here

Recall of a delta whose base lives in another remote pack under concurrent foreground load; replication
of delta-coded objects; a WAN with real TCP slow start and loss (the proxy has neither). See HANDOFF.tsv.
