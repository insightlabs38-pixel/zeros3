# MA2148: Check older-group membership only for deciding tombs

A compacted record that isn't the winning tomb never consumes the outside-group decision. Keep the winner and only necessary membership read under their existing index lock. Preserve the existing compaction scan, checksums, tomb retention, legacy unlink, publication order, and group live-byte accounting. No format or index-layout change.

[MA2139](../ma2139/) and [MA2144](../ma2144/) isolate this prerequisite: paired compaction CPU 0.736× on the curl fixture and 0.524× on zstd, all pairs lower, with exact logical output. Benchmarks intentionally favor supersession; no whole-engine speedup claim. This candidate does not coalesce older-group slices or touch the scratch-buffer policy.

The independent retained-tomb test compacts a sealed group while a prior publication stays in a separate untouched group. The deciding tomb is re-appended, the older group remains, and reopened authority state and raw object bodies match. The original drop case remains covered. Ten focus, eight race, 144 exact proof/layout rows, 54 signed responses, both Linux builds, and a fresh exact staging application passed. Apply the standalone diff to pinned DF81 `4074ce8`, resulting engine `e010b881e21373aa5c257722a86605076bb2268e`.
