# LR1072: a sensitivity envelope for merging a small late trace tail
Inputs pinned at 0f83e2d8395de0662f3980835af14c3166c01638:
LR1066 new encoded bytes and LR1068 actual DuckDB file-interface reads.
Model compares rank-clustering or fixed prefix with leaving a single
append tail; weights are hypothetical, not cloud tariffs or RTT.
- Localized late-hit, equal read/write byte weight, no call penalty:
  rank recluster writes 1,354,633 extra bytes and saves 12,829 per query,
  overtaking append at 106 otherwise-identical cold queries.
- With a purely hypothetical call penalty of one 64 KiB unit, the
  same arithmetic crosses at five because measured calls are 11 vs 7.
  File-interface calls are not proven independent network GETs.
- For localized late-hit, fixed prefix writes more and reads more bytes
  in this control; only an assumed call penalty creates a crossover.
  Bytes only, fixed-prefix crosses after 41 unchanged hits.
- This is a sensitivity model, not a scheduling recommendation. It
  excludes warmed reuse, current physical retention, repack, concurrency
  and changes in selection; hold those as separate decision axes.
- Reproduce: node lr1072/envelope.js lr1066/raw/focus.log lr1068/raw/focus.log
