# MA2391: clean compact-only DF85 small-pack ordering

Sort lightweight entries containing a timestamp and pack ordinal instead of moving entire usage records and hashing ordinal lookups at every comparison. Keep the original stable time/ID ordering, per-tier grouping, cost math, fan-in, selected exclusions, and physical rewrite behavior. The rolling-sum experiment is excluded. MA2386/MA2388 verified both hypothetical and applied physical plans; the measured benefit is selector CPU with many timestamps tied and ~5% allocation reduction, not whole maintenance. Require the actual DF85 merge/restart/crash controls, producer stamps, exact patch reapplication and two Linux builds.


## Result

Standalone producer-stamped engine `7a85d6fd87bd0f09f12192193f494a7b5b48857e` on integrated DF84/85 `1e8387833974f850320e4300b07b1a7cdcfc0d91`. Exact patch replay passed. Five focused tests passed, including all 13 existing DF85 crash cuts, and three focused tests passed under the race detector. Both CGO-free Linux builds succeeded (amd64 and arm64; no ARM execution).

The separate physical MA2388 pilot established identical candidate ordering, resulting pack IDs and surviving object bytes. CPU benefit belongs to timestamp-tied selection (15–20% for 64 packs, 29–32% for 512); ordinary timestamps were near stock. No new merge policy, thresholds, or full-pass speedup claim. Review independently from MA2390 before using a combined patch.
