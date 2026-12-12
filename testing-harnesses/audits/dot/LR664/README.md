# LR664: smaller pages didn't clear the actual packed-demand screen
Inputs: MA2047 exact signed backend demand extents. Demand-only
LRU and contiguous-run model; excludes adaptive splitting,
read-ahead, concurrency and persistent disk charging.

At 1 MiB, 16 KiB reproduces both measured sparse wire totals
(curl 425,984 B, zstd 606,208 B), although not all GET grouping.
Switching the model to 4 KiB saves only 3.6% pooled sparse bytes
and raises model GETs 42→45. 32 KiB adds 46% sparse bytes; 64 KiB
more than doubles. Whole-file 4 KiB savings were below 1%.
No alternative cleared the 5% pooled sparse-byte screen, so
MA2048 skipped expensive native variant builds. No production default.

The [AWS sample's page-widening notes](https://github.com/aws-samples/sample-s3-hybrid-cache/blob/main/docs/CACHE_READ_PATHS.md#operator-warning-amplification-is-workload-dependent)
likewise distinguish clustered and scattered locality; its proxy
is not ZeroS3's backend. [AnyBlob](https://www.durner.dev/app/media/papers/anyblob-vldb23.pdf)
and the [2025 S3 roofline paper](https://doi.org/10.1145/3731599.3767513)
motivate keeping request and byte costs separate. Next isolate
native speculative requests on these paths before changing page width.

`python3 replay-demand-pages.py ../MA2047/native.log`
