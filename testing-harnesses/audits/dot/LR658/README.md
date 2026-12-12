# LR658: equal-physical-cap cache replay
Model both layouts from LR657 with the same per-object LRU, exclusion
and physical 4 KiB block union price. No actual writes, metadata
extent allocations, fsync, partial IO, or transport. Repeated hot
sets are constructed using real LR649 pack-member extents.

- At 1.5 MiB, constructed curl hot set 0→352 hits of 440 touches.
- At 1 MiB, constructed zstd hot set 0→208 of 260.
- Above the threshold that fits both, identical hits; one page per
  object and dense controls do not gain. Under scan interference
  and at lower caps, gains vary with full-file eviction geometry.

This is a threshold illustration, not typical cache hit-rate impact,
and not current ZeroS3's logical reservation scheme. LR659 measures
the physical capacity tradeoff in a real ext4 cache prototype.
Run `python3 cache-model.py --self-test`, then pass LR649 native.log.
