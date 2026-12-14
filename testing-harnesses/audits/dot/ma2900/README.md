# MA2900 · Signed range price of shorter legacy authority paths

8,064 exact timed signed ranges (plus 576 warmups) through native
ext4 grouped, legacy and no-authority objects. A single digest
encode and join gave 6.6% lower median CPU and wall on authority
misses (6/7 pairs), plus 10.6% fewer allocations. Legacy was near
CPU/wall parity with 7% fewer allocations. Grouped reads showed
no allocation change and noisier/slower wall (2/7 wins).

The helper is not a broadly qualified hot-path speedup. Hold the
general replacement; retain the reproducible experiment for
miss-heavy profiles. No lookup, refresh or on-disk behavior was
changed. Reproduce with `bash ma2900/run.sh`.
