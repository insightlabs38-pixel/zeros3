# MA790: Size stock seal verification scratch — screen passed

During exact native checkpoint-free reopen on DF63, verification uses the descriptor only as an initial scratch hint bounded by the old 1 MiB cap. Actual file size, both SHA checks, table/index verification and all replay remain the same. Exact native state matched on every shape.

At approximately 11 KiB max segment size, one native sealed segment allocated 0.399× bytes and eight segments allocated 0.612×. These held 9/9. The real 1.78 MB segment remained 1.000× allocated bytes and the unsealed control was near 1.000×. CPU improved early in the small cases under warm measurements; the large control was 1.042× median with noisy samples. Candidate is still in race qualification, not a memory-limit or latency claim.