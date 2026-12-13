# MA2683: reuse manifest and chunk digests already verified by the reader

Full and delta bundle readers checked each digest, discarded the
decoded chunk digest, and decoded the same string again to build the
chunk plan. Import also rehashed the exact manifest bytes the reader
just verified. Build the plan during validation and pass the validated
manifest digest to the sink. The existing-copy hash still runs. Preserve
ordering, bounds, and validation-before-cap error precedence.

For 900 curl release files plus the native engine source (901 real
manifests, 960 chunk occurrences), every ordered descriptor and verified
manifest digest matched the exact extracted stock reader. Median reader
time in five local repetitions went 1.17 → 0.98 ms; allocations stayed
at about 741 KB. Both lanes had outliers. This measures the manifest
phase, not full bundle import or network latency.

Four focused and four race groups passed, including the integrated
full/delta lifecycle, format effects, and canonical export. Wide
binary/JSON manifest controls are staged separately. No new wire,
store-format, or authentication semantics.

Base integrated DF89/DF90 engine `fdb3c553890488ad1c9da2f38c94a96513e60944`.
Apply `read-verified-manifests-once.patch` with zero fuzz. Native
launcher, archive inputs and exact comparator code are included.
