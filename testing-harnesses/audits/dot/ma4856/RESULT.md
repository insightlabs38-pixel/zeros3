# MA4856: mixed sharing pays; late sharing does not pay in CPU
Independent 16×2,048-row physical signed rosters. All signed summaries
and fresh page hash counts matched in both ordinary and race. “Held” is
the nominal decoded-cache budget counter, not process RSS or heap peak.

| Shape / lane | Fresh checks A/reuse/B | Decodes A/reuse/B | Held MB | Alloc MB A/reuse/B | CPU ms A/reuse/B | Wall ms A/reuse/B |
|---|---:|---:|---:|---:|---:|---:|
| Mixed ordinary | 506/506/506 | 506/199/506 | 0.677 | 37.626/32.060/37.624 | 80.25/62.95/81.39 | 63.77/48.03/66.24 |
| Mixed race | 459/459/459 | 459/221/459 | 0.572 | 37.543/32.832/37.542 | 303.41/246.44/282.34 | 272.55/212.81/248.70 |
| Late ordinary | 488/488/488 | 488/384/488 | 0.843 | 37.522/35.544/37.522 | 72.61/75.54/78.15 | 53.12/58.45/57.28 |
| Late race | 474/474/474 | 474/390/474 | 0.664 | 37.544/35.985/37.543 | 254.01/289.44/291.67 | 230.40/257.82/259.58 |

Mixed CPU beat both controls 3/3 ordinary, 2/3 race, and mixed wall 3/3
in both. Late decoded fewer pages and allocated less, but timing did
not reliably improve; wall beat both 0/3 ordinary and 1/3 race. Disjoint
had no encoding/validation savings and retained no decoded pages, with
mixed timing (1/3 both-control ordinary and 0/3 race). Do not carry the
always-recording variant as a default. A bounded early-sharing admission
gate could retain the mixed win while specifically reverting late and
spread rosters to stock; measure it rather than infer from hit counts.
