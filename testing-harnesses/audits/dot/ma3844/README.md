# MA3844: separate structural intent from decoded residency

All three proven CAR/TAR sources returned exact direct bytes in normal
and race. The narrow top-level request hint restored wide/dense fetched
bytes to stock; enabling already decoded cache priority restored every
warm case to zero new logical fetch. Cold selective CARv2 still needed
33,143 bytes versus 2,150,554 for materialization, with five paired wins.

The guard did not bound a legal 16 KiB of scattered source spans:
cold TAR still fetched 14.535 MB versus 3.886 MB stock (3.74x) and
median time was 1.34x, no paired timings below stock. CAR also
overfetched in this forced geometry. No prevalence claim for the trace.
This guard is not promoted. MA3850 separately prices an existing whole
fallback after measured per-base seek work, gated by materialization
size, and keeps sparse/root budget caveats open.
