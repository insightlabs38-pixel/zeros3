# 155: First-batch admission economics under mixed ingress

D60-S, native DF139 exact engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c, owner 8c8941471b643db3f833a6246fb3f0795041c396. A pipeline slot stays held while its reader waits. Measure actual native known-size independent PUTs to an owned temporary Store, one slot at GOMAXPROCS=2. Slow input pauses deterministically after 128 KiB, while a second fast operation uses a real 8 or 16 MiB body from pinned local historical ELF/source corpora. Ordinary no pause, overlapped active readers and isolated fast-body lanes distinguish scheduling from throughput. No network or third-party test.

Two experiments: original five-mode panel including a **test-only** forced pipeline control to isolate compute from admission; second eight-mode panel adds 512 KiB prefill before native admission, copies the buffered prefix through MultiReader. Never ship the forced control; no production patch. Prefill is a deliberately limited exact-body experimental control, not a safe general ingestion API implementation.

Second panel, four rotations per lane (median fast PUT wall ms and total process allocations per measured interval):

| Mode | 8 MiB wall | 8 MiB alloc | 16 MiB wall | 16 MiB alloc |
|---|---:|---:|---:|---:|
| Alone stock | 20.26 | 1.16MB | 39.40 | 0.61MB |
| Alone prefill | 20.50 | 1.46MB | 45.36 | 1.38MB |
| Paused stock | 32.69 | 0.77MB | 63.16 | 0.89MB |
| Paused prefill | 19.98 | 1.69MB | 41.60 | 1.28MB |
| Active overlap stock | 37.12 | 4.15MB | 74.58 | 5.54MB |
| Active overlap prefill | 38.06 | 6.10MB | 74.97 | 7.05MB |

Initial panel reproduced paused penalty independently (8MiB 36.53 ms vs isolated 24.60; 16MiB 64.23 vs 42.27). Prefill brings early-paused competing PUT near isolated baseline, but solitary 16MiB +15%, overlap allocation +47%/+27%, and no active-overlap throughput benefit. The prefill timing does not resolve pauses after initial admission; allocations are process-wide over the measured interval, not isolated per request. Some large outliers preserved in full receipts. All actual bodies reread with exact content SHA/length and Store Verify(true), ordinary test passes both panels.

Held as a default. A zero-copy first native batch, bounded admission and actual mixed later-pause workload would be a distinct experiment; avoid unbounded per-connection buffering or replacing resource admission. Do not generalize early-pause result to arbitrary network streaming. Reproduce with Go 1.27, pinned engine, GOMAXPROCS=2 and ZEROS3_LZRC131_ROOT fixture root, using both code files and TestBacklogIngest155; initial source is retained as raw/initial-code.go.txt. No cumulative work.
