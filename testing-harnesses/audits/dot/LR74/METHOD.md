# LR74 active: practical regret of screening for native pack compression

Preferred MA122 source 7656862225691384ff6d3b3e65d508b93fb6bc5bb93dee636ecd5b5b99e0b910; read-only closed DF43 1d9128d56b31f1c3a7feb1a2d0c6530579cbaf34. Only audit/dot for publication. This is a lab test, not a default change.

A high order-zero entropy does not rule out repeated longer strings. The existing LZRC gate rejects >7.9 bits/byte but a DEFLATE fallback can already rescue much of the missed storage. Compare real output and decision regret rather than counting detected repetition.

Controls: actual independent-DEFLATE writer, existing full-histogram gate, remove the LZRC gate, and oracle best physical records. Candidates: exact-match sketch plus entropy, sampled conditional variation, and bounded probe windows. Count classifier CPU and actual native bytes attempted, selected codecs, durable pack bytes including all table/index overhead, placement monotonicity across release families, and exact whole/4 KiB reads. Keep default native 64 KiB blocks and 256 KiB record cap; include authenticated current block decoding, ordinary mode when necessary, and byte-identical stock controls.

Freeze training versus fresh families before tuning. Separate IID/rotated repeated random tiles/mixed record controls from actual assets (source/release histories, binaries, parquet and already compressed files). Report false skips and wasted attempts relative to native/DEFLATE pack outcome, not entropy as ground truth. Require material held-out improvement, bounded CPU overhead and nothing worse than +1% logical pack bytes on any held family; no promotion on win confined to synthetic control. Preserve the negative evidence and complete candidate code.
