# DF33 ideas and hand-offs

| id | idea | mechanism | value seen / expected | cost | uncertainty | why deferred | next discriminating experiment |
|---|---|---|---|---|---|---|---|
| I1 | Batch formation by affinity | order or split a cold batch so each pack holds one compression family | mixD loses 2.7% vs its parts packed alone (9.50 vs 9.25 MB, `raw/multi-oracle.txt`); a second dictionary recovered only 0.8-1.1% | staging order, pack count, retention cohorts (DF37) | high: real stores mix by time, not family | retention and locality interact; DF37 owns cohorts | split mixD by 8-mer affinity into two batches; compare cold bytes and dead-pack bytes after a prune |
| I2 | Multipart context > 256 KiB | ordered codec-7 parts bound by one digest in the block header | F15 research codec at 1 MiB: further gain only on jsonB/npmB-like packs; at 256 KiB DF33's ladder already stops below the top on jsonA | new record kind, part authentication, larger window per reader | medium | ladder rarely wanted more than one record; read index and memory grow 4x | rerun the ladder with a 1 MiB research cap on jsonB and the holdout JSON family; adopt only if > 3% beyond 256 KiB net |
| I3 | Second dictionary per pack | F17 assignment | refuted at sized contexts on 6 of 7 dev families even with an oracle | per-record encoder switching | low | B3 | none unless I1 fails |
| I4 | Chained root priming (F18 D8) | prime a root chunk with its predecessor | control only; versions are served by delta lanes | predecessor reads on random access | high | breaks independent block access | measure on CDC-only stores with no delta lane eligible |
| I5 | COVER for hot/warm DEFLATE dictionaries (F15-I017) | same selector with DEFLATE trials | unknown; DEFLATE uses only the last 32 KiB | hot-path staging CPU | medium | DF33 scoped to cold LZRC | `stagePackDict` with COVER on npmA hot tier |
| I6 | Cheaper probes | per-candidate probe of 1 MiB, or progressive elimination | selection is 0.8-1.4 s per 32-72 MiB pack after parallelism | - | low | measured cost already bounded | half the probe on dev; compare choices |
| I7 | Read index without dictionary copies in older stubs | rebuild indexes of stubs written before DF33 | one dictionary stream per old stub | a remote rewrite or local rebuild | low | old stubs are correct, only larger | count stubs on a real store |

## Hand-offs
- **DF34 (pricing):** the planner still prices cold records without the pack dictionary (DF32 hand-off kept). Measured
  per-pack facts for a price model: selection CPU 0.8-1.4 s wall (4 workers) per 32-72 MiB batch; chosen size and
  net saving are deterministic functions of the batch; the dictionary is resident per pack read (up to 256 KiB + model,
  cache of 64 entries, up to ~17 MiB) and costs no remote request (cited copy in the stub index).
- **DF35 (metadata):** small-object stores spend 1.1-1.7 MB of metadata per store beside cold packs that are now
  0.44-2.1 MB (jsonA: alloc 1.3x cold bytes after DF33); one-block records still carry a 36-byte table header and
  digests (F15-006).
- **DF36 (decoder/cache):** window pool per cached dictionary (dictionary + 64 KiB per concurrent block decode,
  sync.Pool); dictionary-less LZRC spans still allocate a window per span (Dot MA5-002).
- **DF37 (placement/cohorts):** dictionaries are pack-local: gc/repack retire them with the pack; mixed batches lose
  ~2.7% (I1).
