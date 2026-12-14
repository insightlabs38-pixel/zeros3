# MA3026 · Separate exact single-digest proof from ordinary diff

On 16,384 equal rows naming one digest, the split proof ran
at 0.100× paired CPU (8/8; A/A 1.009×) with cumulative
allocation 27.97 MB→4.5 KB per 32 comparisons. A sampled
foil with an unseen different row fell through, continued
from the already proven prefix and returned the original
exact counts. Unique, late, ordinary repeated, length and
phase controls tracked A/A; disjoint was 1.046× CPU versus
0.953× placebo, so do not claim a universal timing win.

All 264 math captures, 18 signed archive pair comparisons,
and independent DF93 math/parallel read checks matched.
This supports a narrow standalone proof path, not the
weaker adaptive reservation heuristic.
