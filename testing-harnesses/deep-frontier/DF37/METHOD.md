# DF37 method

## Question
Can online maintenance converge to the storage state an exclusive maintenance window reaches, while serving,
without per-pass work proportional to the store and without waiting an interval per budget slice?

## Lane harness
`TestDF31BenchServiceContinuity` (zeros3_df31_bench_linux_test.go), extended for DF37:
- a real `NewServer` handler with SigV4 on loopback; 4 readers (70% whole GETs, 30% 64 KiB ranges) and one
  writer of new versions (every 50 ms); every read is checked against all bodies acknowledged or in flight;
- remote = an in-process local S3 (df22Remote) behind a shaper (20 ms RTT, 200 Mbit/s); `REMOTE.json` set
  before the server starts; the built-in tier policy (history cold, current hot);
- phases: 5 s steady traffic, maintenance (writer paused in quiet lanes), 5 s after; deep verify, census of
  hot packs, allocation per store directory, remote objects listed in the bucket vs `remote status`.
- lanes: `exclusive` (server stopped, `tier rebalance -apply` with offload, collect, restart), `online-quiet` /
  `online` (passes back to back, writer paused / active), `runner` / `runner-off` (the background runner at a
  15 s interval with rotation and continuation on / off).
- inputs: DF31's synthetic text family (dev); `ZEROS3_DF37_CORPUS` loads a pinned public panel's versioned
  members (70% of each key's versions as fixture; the writer PUTs the remaining versions, then authentic members of
  `ZEROS3_DF37_POOL` families over random keys, or incompressible bodies without a pool).

## Measures
Allocation (st_blocks) before/after, per directory; maintenance wall and whole-process CPU (includes serving);
passes and continuations; per pass: wall, misplaced/placed packs, rotation (eligible/rotated bytes, waiting),
classify and remote-step microseconds, offload objects; GET p50/p95/p99/max and longest stall during and after;
failed requests; remote PUT/GET bytes at the shaper; remote objects (status and bucket listing).

## Incumbent and equivalence
`runner-off` is the candidate binary with `segRotateMinBytes=MaxInt64` and `maintContinue=false`; on dev it
matches the DF36 engine's lanes (raw/phaseA-df36-engine.jsonl: online-quiet 47.8 MB; runner-off 46.8 MB).

## Limits
One 4-vCPU host; in-process client and remote; simulated WAN; page cache not dropped; whole-process CPU, so
maintenance CPU is not separated from serving CPU in runner lanes (duration-proportional); no power loss.
