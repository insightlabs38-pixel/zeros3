# MA1732 | Compact the read index without changing serialized bytes

The incumbent parser keeps the serialized buffer and expands every descriptor into a Go struct with an offset, kind and slice. Its cache charge tracked only encoded bytes. The candidate keeps the verified buffer and one data start per entry, reads numeric fields directly from the fixed descriptor table, and bills the retained buffers. The indexed byte views and hit/miss results match exactly.

| Fixture | Entries | Incumbent retained estimate | Compact charged bytes |
|---|---:|---:|---:|
| Verified archive pack | 27 | 5,848 | 4,992 |
| Native raw dense pack | 4,096 | 499,600 | 368,536 |

Seven alternating pairs: for 32 parses of the dense index, allocation fell 5,244,416→1,313,280 bytes. Median 65,536 mixed hit/miss lookup time was 6.92→5.61 ms (archive 1.51→1.01 ms). These are isolated parser/lookup results, not remote request-latency claims. Current cache-specific key/map overhead and the existing one-large-entry exception are separate from the retained-buffer charge. Qualify the actual remote read and eviction behavior before selecting the patch.
