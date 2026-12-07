# MA270 complete: opt-in replay cache can retain unreachable old bodies

**PROMISING narrow experiment, no default.** Verified replay names its body and its flight with the store cache epoch. An old-generation body cannot match a new lookup; old bytes remain byte-charged, not a stale serving result. Eviction can release them under later pressure. The separate question is whether old, unpinned bodies should retire promptly when a new-generation request sees them.

The exact extracted native cache starts with eight 32 KiB entries and the experiment introduces a new epoch, then two new bodies. With zero to four existing readers, stock retains the full 256 KiB into the next epoch and 6–7 old entries at the end, depending on its eviction choices. An explicit retired-before-epoch pass keeps only 0–128 KiB while those old readers are pinned; after their reads finish and the second pass runs, just the two new bodies (64 KiB) remain. Existing reader bytes and EOF, resident cap, and counters agree. Three repeated race-enabled executions; no network, driver, or physical measurement.

Keep the experiment only. An integration would need a bounded check when the epoch advances and an unpin-aware cleanup, not a sweep on every hit. The path is opt-in and the experiment does not establish a broad win, unusual memory failure, or default behavior change.
