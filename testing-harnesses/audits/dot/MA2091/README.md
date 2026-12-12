# MA2091: exact, size-gated authority piece work
Pinned DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`; engine
`0f8d05c417ca849654a0df777904e692cd217272`.
Reserve the validated-count piece slice only when the entire count
is in 4–2,048. Do not reserve a cheap-looking prefix that must then
grow in a wide list. Hash existing canonical tuples with fewer
SHA-256 writes only for lists of at least 256. The checksum check,
piece validation, ordered digest and record bytes stay the same.
The explicit before-digest remaining-length check refuses incomplete
records without changing valid views.

MA2088 found the medium parser allocation win and wide-list hash CPU
benefit independently. This patch's native tests compare field values,
piece capacity and exact program identities across both thresholds.
Generator definition digests stayed unchanged; no format or stored
identity change. MA2092 measures the signed path separately.

Qualification: 144 exact release envelope/layout comparisons, 54 signed
lifecycle responses, focused DF42 cache reads, five focused/three race
checks, both Linux builds and a fresh exact portable staging.
