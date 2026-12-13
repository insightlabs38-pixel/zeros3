# LR762: signed scanner study with the large-object HEAD path restored

LR761's 84 MB warm repeat hit the production HEAD Content-Length
bug. Use the qualified MA2602 correction and the same exact-source
fixture, and compare stock/stock with a bounded scanner/SHA pipeline.
Separate cold and fully reused destination arms; capture complete
transfer wall, CPU and bytes as well as exact output. No default
scanner change unless the end-to-end results justify it.

All 18 signed native sync arms passed, with identical full
SHA-256, exact transfer statistics and commit counts. On the
84,152,320-byte CMake release, median cold wall time was
496.05/472.45 ms in duplicate stock lanes vs 447.45 ms with
the two-buffer scan; CPU was between the stock duplicates.
The reused path uploaded zero and fell from 447.63/449.50
ms to 382.86 ms, with ~0.61 MB additional allocator traffic.
Only three interleaved repetitions; not a cold-disk or WAN
claim. The smaller curl holdout and busy-load limits matter
before considering a targeted policy.
