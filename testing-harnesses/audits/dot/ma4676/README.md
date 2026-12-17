# MA4676 complete: exact ext4 scratch coalescing before remote offload

DF119/120 owner, existing pack and offload formats. Each arm verified the
32 original payloads, built one native replacement per group, used the
normal authenticated upload/proof, and reopened to exact payloads.
All four physical/count/readback receipts were identical normal and race.

| Source body | Merge fan-in | Initial KiB | Pre-offload peak KiB | Retained stub + sidecar KiB |
| --- | ---: | ---: | ---: | ---: |
| 6 KiB | 4 | 256 | 284 | 96 |
| 6 KiB | 32 | 256 | 452 | 12 |
| 32 KiB | 4 | 1,152 | 1,284 | 96 |
| 32 KiB | 32 | 1,152 | 2,180 | 12 |

[MA4664](../ma4664/README.md) found 384 KiB after direct offload of
32 original 6 KiB packs. Fan-in 4 avoids that growth with only 28 KiB
extra in the pre-offload scratch overlap in this fixture. The 32-way
merge uses 196 KiB overlap for the same inputs. Peaks here exclude
publication of stubs/sidecars and non-pack allocations. These are staged
scratch packs, not live-root consolidation or prune estimates.
[MA4692](../ma4692/PLAN.md) tests the existing live repack path and root shape.
