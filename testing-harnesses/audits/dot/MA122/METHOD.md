# MA122 active: speculative blocked-record staging

Preferred MA121 source 8745dbe8f60930ec66d991fc9c98fda1d523a77ff5881625bd99f39df2dbf4d0, on closed DF43 1d9128d56b31f1c3a7feb1a2d0c6530579cbaf34. Publish only audit/dot. Reuse LR73's observation that modest component compression decisions can disappear in pack totals; this audit targets actual memory and processor work, not a new wire codec.

Audit packCompressor staging around the independent, restartable DEFLATE and cold native encoders and their packBuilder caller. Both restartable paths allocate a record-sized output arena before the first block; examine a bounded reserve and growth control, lower-bound reject, block digest timing and preservation of independent compression scratch. Compare tiny/mixed/large incompressible and compressible genuine records plus transitions between compressor modes used by the writer. Failed trials may discard temporary bytes, but acceptable codec choice, exact records, round-trip content, charged sizes and intentional stored dictionary copies must not change.

Use new versus reused compressor instances and alternating buffered/native workloads, A/A and paired whole-pack blocks, actual authenticated V1 packs and focused root regressions. Keep only qualified improvements; preserve every serious alternative and continue.
