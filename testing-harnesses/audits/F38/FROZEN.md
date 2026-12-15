# F38 frozen confirmation spec

Frozen 2026-12-15, before any held-out corpus was fetched or generated, and before any scored run.
Dev families (d-*) and all exploratory runs before this commit are exploratory, not confirmation.
Engine pin research/next fd67455d9 (DF103_COMPLETE). Candidate = patches/F38-N1-recipe-cache-and-zstd-race.patch on the pin.

## Held-out families (untouched datasets and writers; built with code/gen38.py and code/fetch38.py)
- h-sq-auth: authentic SQLite, mendeleev wheels 1.0.0, 1.1.0, 1.2.0, 1.3.0, 1.4.0, member ending `elements.db`.
- h-sq-gen: SQLite on SQuAD values, 20000 rows, 6 versions, seed 3811, page size 8192, WITHOUT ROWID,
  events {2: bulkdelete, 4: vacuum}.
- h-sst: genuine RocksDB SST (rocksdict) on SQuAD values, 30000 rows, 6 versions, seed 3812, zstd, restart 8, block 8192.
- h-pq-polars: Parquet by the polars writer on SQuAD values, 12000 rows, 6 versions, seed 3813, snappy.
- h-rand: high-entropy control, seed 3814.
No authentic held-out Parquet history was found in time; this is a declared thin spot, not a later substitution.

## Arms
- E-default / E-strong: the engine at the pin, policies `default` and `strong` of code/zeros3_f38lab_test.go,
  stages `sogsks`, F38_CHECK=1 (verify-deep plus byte-exact reads of every version).
- N1: the candidate binary, same family, policy and stages, interleaved P C C P P C on one host.
- L: lab arm TestF38Long over TestF38Probe's novel-component stream, minMatch 64, depth cap 4 (primary);
  depth cap 1 and 16 reported as frontier only.
- X: external references (code/ext38.py): xz -9e and zstd-19 per file, solid xz, solid zstd-19 long.

## Hypotheses and thresholds (each scored pass, fail, or evidence-blocked)
- H1 (N1 reads): on every held-out family where the engine applies an SST or Parquet representation, N1 cuts warm
  4 KiB range p50 by at least 30% versus the pin, with identical F38OUT digest, physical bytes within 0.5%,
  all reads exact, and the pin's A/A p50 spread under 10%. Families with no representation applied: not scored.
- H2 (coder loss dominates): solid xz of the novel stream is at most 0.5x its per-component deflate on at least
  3 of the 4 structured held-out families.
- H3 (long-range identity): L (64, cap 4) stores at most 0.85x per-component deflate on at least 3 of the 4
  structured held-out families, every encoded component passes the sha256 oracle, average transitive bases
  per encoded component is at most 10, and the control has no encoded component.
- H4 (SQLite): on both held-out SQLite families the engine's default physical bytes are at most every
  page-structured lab arm (P0, P1, P2, L priced with recipes) on the same history.
- H5 (exactness gate): every engine run of every arm passes F38CHECK; any failure fails the arm outright.

## Rules
- No threshold, arm or family changes after this commit. Anything run later that this spec does not name is
  labelled post-freeze and is not scored.
- Timing is measured on one shared host; latency claims are same-host interleaved only.
