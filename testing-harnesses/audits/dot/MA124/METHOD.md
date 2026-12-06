# MA124 active: remove blocked-span copies without changing read geometry

Selected MA123 source bb2bc5d934def947ff4aae38f04edbb2190e1138ea15134611439b4a2190c346 on closed DF43 1d9128d56b31f1c3a7feb1a2d0c6530579cbaf34. Observed research/next 9f667cef01adc03e4bbb003e40eb08e99059eba3 is DF44 mutant-run progress, not a batch close; do not adopt. LR75 kept the current geometry after held-out regressions.

Sweep blocked local partial reads: A) parse borrowed immutable window header bytes without copying them; B) consume the returned compressed payload view while retaining an owned decoded result; C) decode dictionary-free LZRC into the final block destination, retaining model semantics and checked decode; D) see whether small caller-owned table arrays remain stack-resident and win over current allocations. Remote full/read paths, signed checks, record/block digests, read bounds, EOF behavior, fallback and wire bytes must remain correct. Evaluate patches independently before composition.

Use exact payload bytes, matched physical window counts, both codecs and both cache states. Cover raw and compressed subblocks, signed 4–256 KiB slices, source/window alias separation, old view after eviction, concurrent requests, short final blocks, dictionary controls and remote ReaderAt. Separate allocation bytes from backing-window residency and block-decode CPU. Keep the branch audit/dot only.
