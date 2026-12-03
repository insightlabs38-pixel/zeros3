# F9 state

- Audit: F9 — Compression algorithms and information-theoretic frontier
- State: **active — checkpoint 1**
- Run token: a217f13708dd2a5ed243537a6dade6fc
- Lease-until: 2026-12-03T06:53:18Z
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

- Part A: Go matched panel (deflate6, lzrc 16/48, 64/128, 256/273; fixed64 and cdc64; restart oracle) running;
  Python zlib/LZMA matched panel to re-run on all objects when Go finishes.
- Part B: delta inspector written (code/zeros3_f9_delta_test.go); yq DF25 lane rebuild next.
- Part C: cache exclusion of canonical/deep nodes confirmed in source (pairOpts, generate); timing next.

## Next

- Finish A table, B decomposition (yq 6.38 vs xz 5.23), C timing; then findings, docs, close.
