# MA2985 · Retain only distinct-manifest ordinals in the DF93 query

The current reader snapshots current objects, history, uploads
and snapshot roots, then copies their keys and IDs into a second
memberRoot slice. Keep the immutable original allocations and
store compact int32 manifest ordinals alongside them instead.

Preserve root visit order, exact text spelling and formatted
identity, separate manifests that share an ID but not a digest,
signed bytes and the freshly verified manifest decoder. Existing
DF93 oracle cases must pass with the candidate active, including
damaged manifests and repeated/shared roots. Start with
moderate and large snapshot mixes and stock/prefix/A-A controls;
never trade correctness for a timing gain.
