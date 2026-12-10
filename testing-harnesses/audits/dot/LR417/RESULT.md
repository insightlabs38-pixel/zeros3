# LR417: compact SST blocks cross the 1 MiB entry threshold

On both real 8,192-block wide tables, replace 120-byte typed block rows with 24-byte rows and retain separate codec/layout exceptions only where present. Exact typed data and complete and partial native replay matched the original; no format change. Each wide charge fell **1,585,856 → 799,448 B**, with ~1.59 MB → ~0.75 MB independently retained under GC. The LZ4HC control required an exception for all 75 blocks and saved little (~1.1 KiB). That shape should not be treated as equivalent to wide defaults.

The test inflated the whole compact table to verify it, not a proposed serving method. MA1114 tests selective block expansion with an optional tested sparse index at the same shared 4 MiB limit, which has a 1 MiB per-entry threshold.
