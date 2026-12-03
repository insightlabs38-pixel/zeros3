# F9 state

- Audit: F9 — Compression algorithms and information-theoretic frontier
- State: **closed — LIMITED** (lease released)
- Run token: a217f13708dd2a5ed243537a6dade6fc
- Claimed: 2026-12-03T05:57:45Z; closed 2026-12-03 (see the `F9 close` commit)
- Audit branch base: 6e2496619e7ff0a93f32c761176511223993fc01 (DF26 close: DF26_EFFECTIVE on research/next)
- Primary source pin: 6e24966 (engine identical to DF26 tested a477f50; later DF26 commits are report-only)
- Development at close: research/next f3151e1 (DF27 active, provisional). Its zeros3.go diff from the pin touches
  none of the code behind F9's findings; not used as a baseline.

## Decisions (owner away; recorded here)

- The coordinator assigned this execution F9 only; F10 ran in a separate task. No other audit was claimed.
- DF26 is closed (6e24966); gate satisfied, no polling needed.
- Egress policy denied data.gharchive.org, busybox.net and ftp.gnu.org (403, not retried). Substitutes for the
  matched panel, all from DF23/DF25 pinned sources and SHA-verified: caniuse-1.0.30001800.json (JSON),
  rg-14.1.0 (binary), zlib-1.3.1.tar (archive). DF23 receipts still cover the original objects. grep/sed and
  BusyBox families are NOT RUN for the same reason; caniuse and mime-db families (registry.npmjs.org, DF20
  fixture hashes verified) were run instead.
- Python zstandard/brotli/lz4 bindings are absent. Installing them is an install that a project file (DF23
  refcodecs.py) names, which needs the owner's yes, so none were installed. zstd-19 and Brotli-11 rows come from
  DF23 receipts where object fingerprints match; new runs use stdlib zlib and liblzma.
- Severity: optimization gaps are LOW (F9-003 and F9-005 included); only the repeated canonical analysis (F9-006,
  CPU and write amplification) is MEDIUM. No CRITICAL or HIGH.
- Close as LIMITED, not COMPLETE: parts A–D are answered with measured evidence, but the exclusions listed in
  README.md (egress-blocked families, authentic >32 MiB families, bounded search sweeps, stride oracles, cold read
  latency and memory, DF15/DF12/B6 revisits) are explicit gaps.
- No patches/: every candidate lever changes the stored format; encoder prototypes are in code/experiments and
  were falsified. `git apply --check` of code/experiments/lzrc_litrep0.diff passes on pristine 6e24966.
- Timings are co-located (Go harness and Python reference runs overlapped; another audit ran concurrently).

## Evidence map

- Part A: raw/codec_go.jsonl, raw/codec_ref.jsonl, raw/table_a.tsv/.json, raw/lzma_probe.jsonl,
  raw/codec_lr0.jsonl, raw/codec_price256.jsonl, raw/entropy_headroom.tsv, raw/codec_go_256k.jsonl,
  raw/codec_go_ts593.jsonl.
- Part B: raw/yq_lanes.jsonl, raw/yq_cold.txt, raw/tsjs_lanes.jsonl, raw/cold_tsjs.txt, raw/can-json_lanes.jsonl,
  raw/cold_can-json.txt, raw/mime-json_lanes.jsonl, raw/cold_mime-json.txt, raw/delta_*.jsonl,
  raw/delta_oracle_*.jsonl, raw/wpair_yq.jsonl, raw/yq_lanes_win.jsonl, raw/yq_cold_win.txt, raw/cold_rb.txt.
- Part C: raw/canon_ts-tgz.jsonl.
- Inputs: raw/inputs.sha256. Code: code/. Findings: FINDINGS.md, FINDINGS.tsv.

## Next

- None for this execution. Handoff to DF29/DF30 is the ranked list in README.md.
