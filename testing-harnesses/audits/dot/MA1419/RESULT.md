# MA1419: qualified segment footer capacity reserve

A standalone small change on DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`. Reserve footer capacity in the existing index allocation; hash only the unchanged encoded index, append the same footer, and keep one positional write, the same integrity proof, synchronization and publication order. It never changes the staged replacement builder or the pack format.

[MA1416](../MA1416/RESULT.md) measured at least 548 KB less allocation per paired 4,200-object seal on both formats, with identical packs across all 48 seals. Seal latency was mixed, so this is an allocation-only result. The standalone test independently builds expected bytes from the acknowledged segment and encoded index/footer, checks the published pack exactly, and verifies acknowledged objects on reopen.

Qualification passed: 26 normal and 26 race tests, two repack recovery controls in each mode, Linux amd64/arm64, unchanged producer keys, and zero-fuzz SHA-256 `3c3018cdfa83b6a9babe4846c7a98aa0b7aa4fcd91677a42bd00fa19dc73bda1`. Normal/race and recovery receipts survived a computer suspension; only the unfinished build phase was resumed. This is targeted qualification, not a full root-suite result.
