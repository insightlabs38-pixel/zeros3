# DF44 ideas and ranked queue (stable IDs)

| ID | mechanism | measured opportunity (source) | constraint / risk | exact next experiment | owner |
|---|---|---|---|---|---|
| D44-I1 | Compact pack framing: one digest per record (header 44 B + index entry 52 B both carry SHA-256) | small-object stores after maintenance: framing (RecordHeaders + IndexBytes) = 3.84 MB of 16.9 MB (22.7%) on synth 1 KiB, 0.60 of 2.75 MB (21.8%) on g-small; dropping the duplicate digest is 32 B/record, ~7.6% / ~4.6% of the store (`raw/dev/dev1-*.jsonl`, after_maint.records) | new pack format: fence, previous-binary refusal, repair/verify/remote stubs that index by header digest | prototype a v-next index that stores (offset, len, codec) per entry and the digest once, measure st_blocks on synth/g-small and the open/scan cost | DF45+ (format owner) |
| D44-I2 | LZRC cold parse cost | cold rebalance after maintenance: `lzrcEncoder.encodeBlock` 65-78% of CPU (`find` 28-35% flat, `parse` 12-18%); 1.5 MB/s on g-net (`raw/dev/cold-prof-*`) | output-identical speedups only are free; altered parses change bytes and need frozen cold rules | per-function cycle profile; Depth/Nice sweep on the DF33 holdout (bytes vs CPU); exact early-exit for blocks the entropy screen passes but which end raw | DF45 |
| D44-I3 | DF33 dictionary-selection trials | `selectNativeDict` trial coding 26% of cold CPU on g-net (5 candidates x <= 2 MiB probe, each a full LZRC parse) | selection quality (DF33 R-rules); a cheaper screen changes choices | rank candidates by a cheap coverage estimate, trial-code the top 2 only; compare chosen dictionary and cold bytes on DF33 dev | DF45 |
| D44-I4 | Journal share of small-object stores | journal = 19% of g-small after maintenance (532 KB / 3,143 PUTs, 169 B each; synth 9%) | DF40 sealing runs on its own schedule; retention is owner policy | run the F16 lane with a seal step; attribute sealed vs raw tail | DF45 (metadata) |
| D44-I5 | Native encoder beyond 4 KiB, and for planner pricing | stdlib level 6 vs native on <= 4 KiB: native -1.2% independent, -2.6% preset; `xdDeflateLen`/flate is ~5% of DF43's optimizer CPU | records > 4 KiB amortize stdlib setup; a 4 KiB record hash table loses matches on long inputs | screen ratio/speed of a windowed native encoder at 8-64 KiB vs stdlib, then price the planner path | DF45 |
| D44-I6 | Canonical containers (DF30), segment decode (D42-I3/I6) | not re-measured in DF44 (no such family in dev or h44) | DF30's opt-in contract; Dot exact-replay variants held | carry DF30/DF42 experiments unchanged | later |

Negative / not adopted in DF44:
- Chain depths 32-128 for the native encoder: <= 0.1% smaller than depth 16 at higher CPU (`raw/dev/screen.txt`).
- Larger small-record context (32 KiB): not retried; DF35 measured equal bytes to 16 KiB, which was the reason
  for its size, and removing the CPU cost does not change that byte result.
