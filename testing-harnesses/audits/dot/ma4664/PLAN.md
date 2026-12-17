# MA4664: per-file local space cost of native pack offload

A genuine MA4654 bundle produced two MiB of local stub blocks for
1.686 MB of signed remote bytes. Price before/after *local* allocation
on real ext4, counting sidecars in addition to stubs. Use actual
6 KiB, 32 KiB and 128 KiB raw packs, genuine signed upload/full
proof and exact reopened reads. Explicit synthetic cohorts, not a
default-policy prevalence estimate. No production admission change.
