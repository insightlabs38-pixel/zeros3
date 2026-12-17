# MA4702 complete: actual signed remote collection after tiny repack

On exact DF121/122, prune 31 distinct-root objects, run local GC and
the existing signed collector, then compare the signed listing and
deep verification. One surviving object read back exactly. The shared
live-root controls retained every byte. All six observations match
ordinary and race under the real ext4 fixture.

| Distinct roots, one survives | Signed bytes removed | Signed bytes retained |
| --- | ---: | ---: |
| Direct offload | 195,052 | 6,292 |
| Repack to six packs | 161,912 | 37,352 |
| Repack to one pack | 0 | 198,864 |

All variants retained one remote object, but it contained very
different amounts of payload. This confirms [MA4692's](../ma4692/README.md)
retention geometry for a real collection cycle, not just a model.
The local savings (384→72→12 KiB before collection) do not warrant
unconditional merging of independently aging roots. Do not treat the
shared-cohort sentinel as evidence of identical ownership.
