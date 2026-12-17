# MA4664: signed offload can cost local space for tiny packs

Actual ext4, 32 native packs per case, one genuine signed bundle
using stock grouping. Count retained stub and sidecar file blocks
separately. Every case verifies the complete remote bundle, then
reopens and reads all 32 exact chunk payloads from the signed endpoint.
Normal/race physical figures match.

| Raw body per pack | Before local | After stub | After sidecar | Local change |
|---|---:|---:|---:|---:|
| 6 KiB | 262,144 B | 262,144 B | 131,072 B | **+131,072 B** |
| 32 KiB | 1,179,648 B | 262,144 B | 131,072 B | −786,432 B |
| 128 KiB | 4,325,376 B | 262,144 B | 131,072 B | −3,932,160 B |

The small-pack case gains remote placement but not local reclamation.
The status metric for stub bytes is explicitly a subset, not the
total retained footprint. Counts describe files in this fixture,
not filesystem-wide freed space with hardlinks, caches or open readers.
[MA4676](../ma4676/PLAN.md) tests pre-coalescing under the existing
pack format, including copy-before-release peak. No default changed.
