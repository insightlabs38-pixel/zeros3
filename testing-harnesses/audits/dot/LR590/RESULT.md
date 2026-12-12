# LR590: occupancy model for fixed digest-prefix fanout

For uniform chunk digests, a b-bit directory prefix has expected occupancy `2^b * (1 - (1 - 2^-b)^N)` distinct directories for N distinct chunks. Current ZeroS3 loose files have 8- and 16-bit prefixes; sum the two levels. This counts directory occupancy, not physical space or lookup cost. Multiply by a hypothetical per-directory floor only as a sensitivity, not as filesystem or full-store allocation.

In LR589's 4,096→512 lifecycle, the model predicts about 4,227→731 shard directories excluding the chunks root, versus measured 4,224→734. Its simple 4 KiB floor drops about 14.32 MB; measured ext4 directory blocks dropped 14.30 MB. The 8-bit-only counterfactual has 256→221 predicted directories, but each leaf could be much wider. There is no measurement here of filesystem hashing, concurrent writers, or migration cost.

[CoFS (FAST 2026)](https://www.usenix.org/system/files/fast26-wang-li.pdf) leverages a fixed container-image tree to build a dense metadata index once. ZeroS3's loose chunk tree mutates; that assumption doesn't transfer. Keep the current format. The immediate follow-up is to measure space and writer cost when new content or the just-expired content arrives after offline cleanup, before proposing a product change.

`python3 fanout.py --block-floor 4096` reproduces the supplied hypothetical table.
