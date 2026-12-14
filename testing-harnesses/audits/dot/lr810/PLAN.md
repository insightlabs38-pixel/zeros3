# LR810 — Exact suffix-only locator rows using already-paid routing bits

[Succinct and Fast Tiny Pointer Hash Tables, PVLDB 2026 §5](https://arxiv.org/pdf/2607.28892)
illustrates recovering key prefixes from bucket placement, avoiding
redundant key storage. This experiment differs from approximate
fingerprint filters: a ZeroS3 locator row must restore the entire
32-byte digest and its original row CRC.

In a non-native lab layout, omit only whole leading digest bytes
completely implied by the real run's bucket and resident fingerprint.
Keep exact other fields and CRC and charge unchanged copy of
fingerprint, bucket, and pack tables. Write and sync a physical
model beside naturally persisted 1.1M-row files; verify every
reconstructed row byte. Price actual directory file allocation
including root packs, plus a warm mapped point-read CPU attribution.
Do not create a ZeroS3 disk format.
