# MA1582: cold lifecycle patch requalified on DF73/74

Base commit `6a060cad098a2347326645d02fff33bf072a0d93` (DF73/74
integrated); engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.
[Use this combined patch](remote-offload-read-lifecycle-df7374.patch)
on that base instead of stacking source seals from
[MA1564](../MA1564/RESULT.md) and [MA1579](../MA1579/RESULT.md).
Includes MA1564's offload/read changes plus direct read-index assembly.
Does not include MA1497's local-reader bundle, MA1507 cache/index changes,
frame-width selection, or any experimental cache policy.

Combined qualification: five normal tests and four race tests,
88 exact signed responses in each mode. Includes single PUT,
multipart and reuse, bundle range and whole reads at regular and
constrained cache, direct disk frames, restart and current producer
test. Both Linux architectures build; application matches the
tested source at zero fuzz. Producer checksums, full readback,
record checks and storage formats stay unchanged. This validates
compatibility with DF73/74, not a new aggregate speed benchmark.
