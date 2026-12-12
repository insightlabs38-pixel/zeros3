# MA1736 | Qualified raw-index build and compact read portfolio

One complete patch against DF77/78 6f3505b4ce112793e6ea6245bd2485b0f8933416, including the stock DF23 test-accessor adaptation. Apply with patch --fuzz=0 -p1. This is an alternative to stacking the independent MA1733 and MA1734 producer stamps.

- [MA1733](../MA1733/) uses one verified bounded pass for raw-only index setup, retaining the old builder for mixed codecs. [MA1734](../MA1734/) retains compact descriptors and charges both encoded and offsets buffers in the existing cache.
- Six targeted focused checks, five race checks and Linux amd64/arm64. Verified native raw serialized indexes, finite budget eviction, native cold packs, and healthy localhost remote reads plus offload/recall/collect. No serialized, on-disk or protocol change.
- Independent receipts: raw builder returned half as many file bytes to compute the same proof index; dense compact parsing allocated 75% less and retained an estimated 26% fewer buffer bytes. Do not add these percentages or claim a remote latency improvement.
- Does not enable the proposed persistent or process-local raw index for ordinary local reads. It improves only the existing remote-index feature.
