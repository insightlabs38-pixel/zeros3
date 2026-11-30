# DF9 checkpoint

Status CLOSED. Fixed-catalog global page selection yielded no
complete-storage savings for the full histories studied. Owner
review precedes DF10. [Report](README.md) · [Reproduction](REPRODUCE.md)

## Evidence

- `a44467f` preregistered tzdata, libsamplerate and independent
  libiconv. `9581d9a` qualified the additive cut and froze
  the confirmation. `516a37f` preserved the forward run.
- Across five cell sizes, the exact page-only cut matched local
  choice. On libiconv the metadata prices changed one frame at
  three sizes without reclaiming a page or physical allocation.
- The two libiconv orders matched all 120 allocation comparisons,
  including equivalent-mask aliases, and verified 3,948 signed
  requests. At 1,024 the detached store allocated 8,609,792 B
  visible and 6,524,928 B pruned. Archive used 6,742,016 B visible.
- The survivor cut chose raw frames in all histories. The libiconv
  raw recipe used 5,357,568 B pruned, 81,920 B below CDC. The
  all-raw native control achieved the same pruned storage.
- The encoded-page audit found two libsamplerate layouts above
  the registered 32 KiB byte cap. The capped layouts were rerun.
  All five libiconv page lists remained byte-identical.
- Native frame profiling, isolated heap, raw/CDC fallbacks,
  solver enumeration and placement receipts describe the remaining
  limits. Focused publication, transfer, repair, exact read,
  prior-reader and race checks passed.

The optimizer remains a research harness. Native compiler and reader
compatibility follow the existing wire format. The report records
the implications for DF10 and DF11. [Raw results](results/)
