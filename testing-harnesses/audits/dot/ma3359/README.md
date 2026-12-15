# MA3359: qualified shared-aware archive prefetch

Standalone exact DF103 engine `f3ba161e939fea29fad7da7d9befe5b158b762d6`.
Save the invariant request endpoint once and skip a batch
when fewer than two independent frames can fit the range.
Only a local request may preselect all misses before fetching.
Shared caches keep the incumbent interleaved eligibility and
acquisition order. No grouping, compressed format, or limit
change.

Six normal/race groups passed (served ranges, EOF, primed,
residual and shared proof controls), plus exact producer stamp,
forward/reverse and both Linux builds.

[MA3357](../ma3357/README.md) demonstrated the actual shared
work regression (one original and guarded acquisition versus
eight eager under controlled peer publication).
Prefer this standalone patch over held MA3348. Do not stack
their stamps or infer wall-clock improvement from work counts.
