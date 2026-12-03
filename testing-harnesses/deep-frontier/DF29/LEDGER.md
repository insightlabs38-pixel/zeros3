# DF29 ledger (continuation record)

## Reconciliation (claim 0d1e9c1, base ffe3aa3 = DF28 close)
- Predecessors: DF23..DF28 explicitly closed (DF28_CONVERGENCE_EFFECTIVE). No active foreign lease.
- Host: 4 vCPU Intel Xeon @ 2.10GHz, 15 GiB RAM, Go 1.27.0 (go.mod), ext4-class root fs.
- Corpus: DF23 corpus.tsv dev + val sets fetched with SHA-256 checks (busybox: egress reset, skipped);
  confirm set not fetched (held out).
- Baseline panel (raw/panel-base-4m.jsonl, first 4 MiB/object, 64 KiB blocks, no dictionary):
  LZRC encode 3.0-5.5 MB/s, decode 17 (model weights) to 212 (logs) MB/s.
- liblzma control on this host, identical lc3/lp0/pb2, 64 KiB dict, preset 6, 4 MiB:
  decode bert 14.0 / typescript 87.5 / yq 35.2 MB/s (LZRC 17.3 / 65.7 / 34.2, but LZRC restarts every
  64 KiB); encode 4.7 / 3.7 / 3.9 MB/s (LZRC 3.5 / 3.05 / 3.0). LZRC is at C liblzma parity: the coder
  itself has little per-symbol headroom; levers are parse effort, work reuse, and context/format.
- Profile (encode): parse 25%, find+insert+restore 31%, literal pricing 9%, price tables 8%, emit 14%.
- Reads: local ranges >= 4 MiB are already pipelined across runs (pipeReader, 3 workers);
  staging already encodes records in parallel (stageRecordsParallel). Per-record block parallelism
  helps only records of several blocks (CDC chunks average 64 KiB).
- Audit inputs: F9-003 LZRC frame mode for XD (delta bytes -18% yq, -8.6% TS, -5.1% caniuse),
  F9-009 keep residuals, F9-007 semi-static literals DISPROVEN, F9-008 block restarts (format),
  F15 COVER cold dictionary patch (no format change, holdout -2.57%), F15-012 window pool (reader).

## Milestones (commits on research/next, token 033448d8…)
- 8fb8714 encoder byte-identical 1.11x (generation heads, tree prices, node writes); independence test + mutation.
- 8612c62 LZRC delta frames v1 (integrated in frame selection); 389c81d frozen rule + lanes.
- fd11bbb v2: plan with DEFLATE frames, recode the published envelope (v1 failed dev CPU rule: 3.41x yq);
  parallel LZRC block decode. 94ddff9 parallel frame decode on replay.
- 586b1b7 v3: per-frame admission at the profile's read rates; frozen rule revision 2. Dev and holdout lanes
  ran on this engine (raw/cold-*.txt, raw/lanes-*.jsonl.gz).
- edb6819 byte-bounded served frame cache (reconstruction only: plans and bytes unchanged); final panels.
- 72c37c5 source map regenerated (comment-only diff); final engine; qualification binary built here.
- Rejected: nested base-frame prefetch (slower serial replays), LZRC in candidate scoring (CPU),
  depth/nice effort lanes (no speed lever), fixed signed-latency gate (noise; replaced pre-holdout).

## Audit findings (audit/df-f7-f14 at baf3665, F15 close)
| finding | disposition |
|---|---|
| F9-003 LZRC frame mode | FIXED: xd envelope v4, feature xd4, frames chosen per frame and priced at read rates |
| F9-009 residuals under LZRC | ACCEPTED: the recode keeps each frame's winning program, residual sections included |
| F9-002 LZRC vs liblzma | CONFIRMED for speed parity on this host (raw/LEDGER above); ratio gap not pursued |
| F9-007 semi-static literals | DISPROVEN upstream; not pursued |
| F9-005 windowed >32 MiB | DEFERRED (DF30): caniuse SQLite holdout unchanged for exactly this reason |
| F9-006 canonical recipe cache, F9-008 128 KiB blocks, F9-010/011 program context | DEFERRED (DF30) |
| F11-002 gofmt of zeros3_fb12_records_test.go | FIXED (gofmt only) |
| F13-005 LZRC prefix fetch | DEFERRED (remote read index change) |
| F15-012 window pool | PARTLY: parallel decode pools its windows; the dictionary copy per block remains (32 KiB) |
| F15 COVER cold dictionary patch | DEFERRED, not evaluated (no format change; dictionary selection is DF30 material) |
| F11-009 FB08 race bound | NOT APPLIED (not on DF29's paths); see qualification receipt for the race lane |

## Completion
- Final engine sha256 85753ff5… (72c37c5 = c30620a); tested revision c30620a; receipts in raw/.
- Verdict DF29_EFFECTIVE. Format: xd envelope v4 / feature xd4 (default on, archive and cold, read-priced
  for mixed, never hot/warm). Default-on engine changes: encoder speedups, parallel block decode, parallel
  frame decode, byte-bounded served frame cache. No research flags added except the unexported
  noLZRCFrames ablation (plan-cache key unchanged: plans do not depend on it).
- Nothing outstanding for DF29; handoffs in README.
