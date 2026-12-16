# LR1060: real IBM range geometry, hosted policy replay
[Pinned author artifact](https://github.com/lynnliu030/artifact-eval/blob/ac3d134f6dfcbcd18c7a5a60678ce980ec752d48/simulation/SNIA_traces/IBMObjectStoreSample),
Git blob 1373fcc082d1ad3e9841d0bb90496868afe7d214. The 2,000-row
excerpt's selection and bucket are unknown. Do not redistribute its object IDs
or treat it as a representative customer workload. Parsed and replayed in
the hosted JavaScript sandbox without consuming a native Go slot.
- 1,154 GETs, 578 inclusive partials. Within ten seconds of the previous
  same-size partial GET on the same object (reset on writes/copies): 154
  repeated, 218 other overlaps, zero adjacent, and 122 disjoint. Separate
  64 KiB prefix-to-final-tail pattern absent in this excerpt. An independent
  synthetic epoch control verifies mutation evicts cached pages.
- Compare finite LRU page budgets and charged data reads (demand + prefetch).
  At 64 KiB pages / 16 MiB cache, bounded-demand 2.986 GB, admit-all
  3.002 GB, and repeat-required 3.171 GB. Next-page prefetch reduced demand
  13.63 MB but spent 19.01 MB, so total grew 5.37 MB. The bounded tail
  arm triggered no fetch here. At 4 MiB with 64 KiB pages, admit-all was
  slightly better than bounded; there is no universal admission winner.
- Cache frame alignment, read amplification, and LRU are modeled. There
  is no network, SSD, native cache, stall time or end-to-end p95 measurement.
  Next corroborate independently on a larger raw trace with checked
  inclusive bounds. Do not use the authors' range_count output as ground
  truth because start+end+1 is not an inclusive length.
- Reproduce with Node: node lr1060/model.js /path/to/pinned/IBMObjectStoreSample
  (the script checks Git blob and the mutation control).
