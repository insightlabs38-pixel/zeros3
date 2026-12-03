# F9 state

- Audit: F9 — Compression algorithms and information-theoretic frontier
- State: **active — checkpoint 3**
- Run token: a217f13708dd2a5ed243537a6dade6fc
- Lease-until: 2026-12-03T07:18:20Z
- Claimed: 2026-12-03T05:57:45Z
- Audit branch base: 6e2496619e7ff0a93f32c761176511223993fc01 (DF26 close: DF26_EFFECTIVE on research/next)
- Primary source pin: 6e24966 (engine identical to DF26 tested a477f50; later DF26 commits are report-only)
- Development at claim: research/next 540ea4b (DF27 active, provisional; not a baseline)

## Decisions (owner away; recorded here)

- Coordinator assigned this execution F9 only; F10 runs in a separate task. No other audit will be claimed.
- DF26 is closed (6e24966); gate satisfied, no polling needed.
- Egress policy denied data.gharchive.org, busybox.net and ftp.gnu.org (403, not retried). Substitutes for the
  matched panel, all fetched from DF23/DF25 pinned sources and SHA-verified: caniuse-1.0.30001800.json (JSON),
  rg-14.1.0 (binary), zlib-1.3.1.tar (archive). DF23 receipts still cover the original objects.
- Python zstandard/brotli/lz4 bindings are absent. Installing them is an install that a project file
  (DF23 refcodecs.py) names, which needs the owner's yes, so none were installed. zstd-19 and Brotli-11 rows come
  from DF23 receipts where the object fingerprints match; new matched-geometry runs use stdlib zlib and liblzma.
- Go and Python timing runs share one container; CPU timings are co-located and indicative only.

## Progress

- Part A done: matched receipts raw/codec_go.jsonl, raw/codec_ref.jsonl, table raw/table_a.tsv; liblzma at LZRC's
  match-finder settings raw/lzma_probe.jsonl; LZRC encoder experiments (literal+rep0 parse step, price refresh every
  256 B) in an experimental worktree, both neutral or worse (raw/codec_lr0.jsonl, raw/codec_price256.jsonl).
- Part B done: DF25 yq lanes reproduced (raw/yq_cold.txt: 12.96 / 8.18 / 6.38 MB); delta records decoded and recoded
  (raw/delta_yq_*.jsonl), LZMA conditional and program oracles (raw/delta_oracle_yq_def-archive.jsonl), windowed
  codec on the same pairs (raw/wpair_yq.jsonl) and forced on the lanes (raw/yq_lanes_win.jsonl, raw/yq_cold_win.txt).
- Part C done: ts-tgz plan/plan/apply costs (raw/canon_ts-tgz.jsonl).
- TypeScript JS family: lanes and cold recode (raw/tsjs_lanes.jsonl, raw/cold_tsjs.txt), deltas
  (raw/delta_tsjs_*.jsonl, raw/delta_oracle_tsjs_def-archive.jsonl), pin coded per block (raw/codec_go_ts593.jsonl).
- 256 KiB blocks on 8 panel objects (raw/codec_go_256k.jsonl): LZRC 17.06 MB at 64 KiB, 15.64 at 256 KiB,
  14.45 whole object.

## Next

- FINDINGS.tsv, README, METHOD, REPRODUCE; close.
