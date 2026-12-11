# MA1401: qualified memory-only staging window cleanup

Standalone against DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`; supersedes MA1396 if applying the memory-only change. Keep uncompressed source data local to the encoder; clear a result's payload reference only after the synchronous append consumes it. The pending window, records not yet written and raw bytes needed for output remain protected. No handle, format, codec or pack-order changes.

15 focused normal/race groups, two targeted worker-4 crash subcases in both modes, and Linux amd64/arm64 builds succeeded. Serial and parallel outputs matched the same pack IDs. Producer keys stayed unchanged; zero-fuzz source SHA-256 `4d433f5b11c60c9fab712d43905e4b3245e60dd00cebd47393810e234a72dd69`.

[MA1395](../MA1395/RESULT.md) and [MA1399](../MA1399/RESULT.md) measure distinct retention: up to 1.90 MB discarded input per completed encoded window, and 0.51–1.18 MB already-written payload capacity reachable at the sampled writer point. Those observations are not additive RSS claims. Apply alone to the exact base, not on top of MA1396.
