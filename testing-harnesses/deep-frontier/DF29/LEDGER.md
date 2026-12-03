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
