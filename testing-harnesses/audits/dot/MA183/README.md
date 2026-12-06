# MA183: reuse verified local multipart spans in the native pipeline
**Selected audit patch.** Large multipart completion previously selected a pipeline that ignored the serial path's exact-span proof. The producer now resolves a coincident start and length in increasing order, using the existing cursor over already authenticated local parts. Chunk workers recompute SHA normally when any boundary differs. The writer uses the same pin and length-presence check as the serial mode, and still writes the known unmodified bytes if that reference isn't present. Whole-object SHA, signed request semantics, multipart ETag, and canonical chunk boundaries remain unchanged.

| Signed 48 MiB completion on ext4 | P2 ms before → after | P4 ms before → after |
|---|---:|---:|
| Aligned real release | 75.13 → 72.06 | 95.80 → 72.52 |
| Shifted real release | 75.66 → 67.51 | 83.99 → 75.70 |
| Shifted zero content | 78.45 → 74.16 | 86.81 → 75.11 |

Ten completion requests per cell in two alternating independently compiled runs, parts staged before timing, locally signed HTTP with an already present single-PUT counterpart. These are local medians, not cold storage or upload-to-complete time. Exact manifest SHA/ordered chunks, conventional ETag and full signed GET matched. Unit checks also use a second store without the referenced chunks to require the writer fallback, while ordinary PUT keeps its exact two whole hashes. Native ingestion/part tests and race checks passed; no new configuration or file format.
