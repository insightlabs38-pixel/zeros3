# MA1176: batch catalog lookup is a big all-pack win, not a sparse default

All dry-run decisions, ordering, first errors, target-presence and
already-moved actions matched the original implementation. In the
native 136-object store both alternatives produced the same plan; six
signed ranges and deep Verify matched. The large timing lanes use actual
planner and filesystem stat calls with generated descriptors; this is
not migration throughput.

| Catalog / request | Requested-ID map paired CPU | Binary search paired CPU |
|---|---:|---:|
| 4,096 / all | 0.402× | 0.433× |
| 16,384 / all | 0.122× | 0.155× |
| 4,096 / 128 | 0.957× | 1.319× |
| 16,384 / 128 | 1.118× | 2.261× |
| 16,384 / 512 | 0.628×, range 0.609–1.762 | 1.299× |

The map traded roughly 5–6% additional temporary allocation for the big
all-pack gain. The explicit 128-ID request in 16,384 descriptors lost
consistently. One-ID controls still use the old path in every variant,
so their CPU differences are noise. Select only a guarded large `-all`
candidate for clean qualification; leave explicit/small paths unchanged.
