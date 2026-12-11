# MA1564: combined cold offload and remote read lifecycle

**Use this patch if taking both the cold-offload and read-side
bundles.** Apply `remote-offload-read-lifecycle-df7172.patch`
with zero fuzz to `7f46a23d99a45afe261c205eeb7067023cfeaf32`,
engine blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`.
It combines [MA1540](../MA1540/RESULT.md) and
[MA1560](../MA1560/RESULT.md) with one regenerated source seal.
Take this instead of stacking their separate seals. It does not
include the older local pack-read or remote-index bundles.

Focused combined normal and race pass 88 exact signed responses
each over actual signed single PUT, bundles, and paged/multipart
paths after reopen, including reuse beyond four multipart parts
and constrained bundle cache reads. Direct disk-write tails,
fallback page width and disk-cache restart also pass. Five normal
tests and four race tests; both Linux binaries build. Producer
digests unchanged. Existing full remote verification, key
identity, cache checks and storage formats remain intact.

The constituent reports measure local byte/heap effects and
network request counts on their fixtures. This is not an
aggregate performance claim or an integration into another branch.
