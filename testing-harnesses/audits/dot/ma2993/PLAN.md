# MA2993 · Qualify the relaxed, bounded exact query scheduling guard

Use the one-fifth sample-miss threshold supported by MA2992.
Only reorder sufficiently long local queries with repeated
churn across at least two sample windows; bypass remote packs,
disk locator runs and clustered cases. Sort the selected
manifest ordinals by pack/offset from a stable snapshot,
then resolve and verify each actual manifest as before. No
experimental toggle, I/O or verification shortcut remains.

A constructed 4,096-object interleaved native store must enter
the real guard, then compare independently computed signed
rows while unrelated objects publish and rotate segments.
Run this and the original DF93/damaged-manifest and integrated
DF92/93 oracles normally and under race. Verify exact patch
reapplication, unchanged producer closures and both builds.
