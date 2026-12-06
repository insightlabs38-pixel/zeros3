# LR102: Multipart fallback reader locality and call granularity

Four candidate arms exercised ordinary durable multipart completion, not
the upload-time adoption shortcut. Compare baseline, an owned pack handle,
larger `io.Reader` returns, and both. Reads still verify original content
digests, and every completion computed the same whole-object SHA, multipart
ETag, and canonical output chunk refs. The held panel streamed committed
bytes back to SHA verification outside the timing region.

| Native comparison | Baseline → variant |
|---|---:|
| Packed random held, handle open count | 240 → 4 |
| Packed random held, coalesced reader calls | 267 → 54 |
| Packed periodic held, handle opens | 63 → 2 |
| Packed repeated held, handle opens | 124 → 6 |
| Artificial delay of 250 µs at each open, median paired handle time | 0.152× |
| Artificial delay at each verified record read, same comparison | 1.025× |

Unshaped held handle time was 0.942× random, 1.054× periodic and 1.009×
repeated. The truly loose control had no pack opens and 1.064× for handle
reuse; the initial fixture named loose still used packed records because
its environment option was applied after engine initialization. Corrected
control launched with direct pack disabled and no pipeline, verified
0/240 source refs packed. Delay rows are deliberately synthetic and not
a real remote-device result. Coalescing saves calls but not consistently
elapsed time. **Preserve as previews only.**

Important implementation boundary: the current generic packed read uses
the presence of a handle to request additional table validation on blocked
codecs. A future serving-handle candidate should express its preexisting
validation policy separately rather than assuming the handle is purely a
descriptor cache. Maintenance proof behavior must not change.
