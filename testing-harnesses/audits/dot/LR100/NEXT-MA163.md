# MA163 next: Bounded adaptive physical grouping in ListObjectsV2

Start from MA162 selected and LR100 preview. Compare 64/128/256/full windows,
lookahead gates spanning multiple positions, strict failure ordering, and
a no-new-cache-error contract. Include exact 16 busy and repeated pagination
controls, 4 vs 32 pack interleaving, monotonic-then-interleaved keys, and
real signed mixed-arity output. Aim for a defensible small adaptive candidate,
or retain all as previews if the cost dominates. No new on-disk fields.
