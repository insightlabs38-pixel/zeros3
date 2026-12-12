# MA2037: repeated directory scans during warm-cache startup eviction
Actual ext4 files, preexisting object pages, sorted old-file eviction.
Stable directory fixture only. Both plans select the same files and
retained physical blocks, excluding the same keep object. Two
alternating pairs per case.

At 4,096 files, evicting half took 2,048 enumerations and
2.60–2.62 s with one-at-a-time scans, vs one enumeration and 15–17 ms
in the fully batched prototype. At 1,024 files 150–399 ms vs 3.3–3.5 ms.
These are directory eviction phases, not a signed cache-hit claim.

MA2040 tests a conservative bounded batch in the actual disk cache
and re-enumerates across batch boundaries; this prototype does not
establish behavior while independent processes change the directory.
No product patch in this experiment.
