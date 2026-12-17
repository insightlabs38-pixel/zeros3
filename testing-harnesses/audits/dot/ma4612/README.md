# MA4612: bounded ring for the authenticated bundle trailer

One genuine signed bundle with six native packs. Every arm hashed
6,679,438 bytes via one successful GET and checked exact member tuples.
The ring kept at most one MiB and extracted only the required suffix.
Wrap/read controls independently matched each tested native fragment
size and suffix in ordinary and race tests.

Ordinary median process allocation 14.60→1.15 MB across four
interleaved pairs; race median 14.62→5.36 MB. Both modes retained the
full bundle proof and exact bytes; local runtime generally improved,
but this is not a WAN or prevalence claim. The ordinary plain-pack
path was not part of this test. [MA4652](../ma4652/PLAN.md) qualifies a
separate bundle-only producer, with signed retry and deliberate footer
wrap controls.
