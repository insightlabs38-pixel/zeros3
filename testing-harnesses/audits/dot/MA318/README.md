# MA318: Shared LZRC price trees help their own component, not every native encode

**Not selected.** Reuse forward-tree prefixes for all slot prices and
calculate each special distance's length-independent suffix once. Use
bit-reversed leaves for the align table. Compare against the same price
epoch and exact output grammar with the slot-only ablation.

1,200 randomized probability tables matched the incumbent, and all 14
first native lanes plus 18 confirmation lanes are byte-exact, including
tight bounded-output calls. The isolated table-refresh loop took .447×
stock (A/A .977, slot-only .768).

| Confirmation lane | Whole-encode CPU both / stock | Stock A/A | Slot-only |
|---|---:|---:|---:|
| Periodic cold | .853 | 1.044 | .933 |
| Periodic primed | .891 | .971 | 1.018 |
| Runtime source cold | 1.011 | 1.038 | 1.041 |
| Parquet primed | 1.082 | 1.055 | 1.018 |
| Toolchain bytes cold | 1.002 | .997 | 1.004 |
| HTTP source heldout cold | 1.062 | .984 | 1.027 |

CPU accounting accompanies the confirmation because an earlier wall-only
run had noisy intervals. The component win is real, but performance does
not generalize enough for a preferred overlay.
