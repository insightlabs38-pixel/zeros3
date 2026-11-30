# DF10 checkpoint

Status CLOSED. DF10 retained a native opt-in exact gzip archive
reader. Owner review precedes DF11. [Report](README.md) ·
[Reproduction](REPRODUCE.md)

- `1c47623` preregistered the research. `f74e2a6` preserved CPU
  profiles and the prefix map, shared-index, and GF7 alternatives.
  `29d76a6` froze the retained archive mechanism. `03bebb9`
  corrected the benchmark's source-counter observation boundary.
- Contiguous chronological buckets preserve candidate order and
  exact work charges. Indexed replay reuses predicted-header tokens
  and narrows sparse plaintext lookahead. `ZEROS3_ARCHIVE_BUCKET_REPLAY=1`
  selects the format-preserving path.
- Two acquisitions verified 1,536 signed requests, 192 cold
  evictions, exact root IDs, fixed allocation, and DF9-reader
  compatibility. Against the faster incumbent whole schedule,
  mean CPU fell 24.4% on CRAN maps and 17.6% on GNU Readline.
- Four-client indexed throughput rose on both histories, with
  14–16 MB higher sampled peak live heap. First-byte and cold
  tail results vary by schedule and family.
- The explicit-header development probe exposed additional
  sparse access potential in the existing archive format. On
  libiconv, it reduced 4 KiB mean CPU from 31.32 to 8.35 ms
  with 12,288 B additional allocation. It remains test-only.
- Native proof, fault and repair discovery, transfer, cold
  exact bytes, race, bounded fuzz and the single-file build
  passed. The 8 MiB GF7 cap remains in place. Bounded streaming
  re-emission proved exact gzip bytes above it.

The report separates retained engine work, archived experiments
and implications for DF11. [Raw evidence](results/)
