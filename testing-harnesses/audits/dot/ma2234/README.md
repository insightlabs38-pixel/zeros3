# MA2234: Integrated remote serving and offload source portfolio

Apply `df81-remote-source-portfolio.patch` to original DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Engine `71bee377d277a2e1ebed13b1b23c5062425bbaee`. This combines the MA2223 portfolio with MA2228 sparse protected-manifest lookup and MA2233 read-index builder header/direct fill work. It does not include buffered singleton or bundle trials, changed gap coalescing, lookup memo, new codecs, format changes, or cache policy changes.

One shared generated source fingerprint is refreshed. Pack and producer digests, original deterministic root ordering, standalone/paired verification, and protected manifest policy are retained. The qualified delta comprises generated-source-identity and normal implementation changes, plus upgrading existing tests to inspect compact records through the same accessors.

The fixtures include exact signed cold/warm ranges, actual readback and file digest verification after independent clones, metadata protection on persisted locators, active inline/paged multipart completion, and a pinned stock builder witness for 150 exact index/table comparisons. This is targeted integration qualification, not a full root-suite or end-to-end throughput claim.

For reproduction use the driver and its baseline-staged inputs, or apply the patch and copy the MA2193, MA2198, MA2209, MA2218, MA2224, MA2228 and MA2233 tests. In the test copy of MA2233 use the compact index accessors as in the driver. The split race matchers keep the serving and publication checks separable.

Qualification complete: 17 focused, 10 serving and 6 offload race checks, producer identity, and Linux amd64/arm64. Each combined suite checked 286 exact signed responses and 150 read-index/table comparisons across the targeted fixtures.
