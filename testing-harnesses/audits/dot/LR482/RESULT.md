# LR482: price manifest/body tiles on real pack extents

The stock baseline was reconstructed from validated native pack locations and matched exact original offsets. Then model reordering only within each existing pack: emit the current manifests for a key tile, followed by their same-pack bodies, preserving record lengths and pack membership. Bodies shared by more than one root appear once. Two native 2,400-object interleaved-tenant stores (plain and richer metadata with earlier versions), both deeply verified.

| Layout | Modeled read calls for 1,000-key LIST, plain / rich | Point GET file pages over 2,400 objects, plain / rich |
|---|---:|---:|
| Stock actual packing | 1,000 / 1,000 | 2,881 / 2,883 |
| Four-key tiles | 253 / 255 | 3,596 / 3,603 |
| Eight-key tiles | 129 / 133 | 4,455 / 4,451 |
| Sixteen-key tiles | 66 / 71 | 5,014 / 5,007 |
| All manifests first | 9 / 10 | 5,280 / 5,281 |

Four-key tiles preserved exact needed LIST bytes, cut modeled call count ~75%, and increased point file-page coverage ~25% instead of ~83% for manifest-first. No pack bytes changed in the model. This is an offset/byte geometry model, not a cold or signed latency result. Next compare byte-budget tile sizes and later require actual writes, signed point and LIST controls before any recommendation.
