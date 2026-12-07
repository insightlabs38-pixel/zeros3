# MA313: Keep LZRC direct-distance range state in registers

**Select the local-state branch, not the borrow-mask alternative.**
The direct uniform-probability distance bits keep range, code and refill
index local for one symbol, preserving the existing branch and exact
past-end refill semantics. No encoding, model, or frame change.

| Whole native blocks (confirmation) | Branchless / stock | Local branch / stock | A/A |
|---|---:|---:|---:|
| Random | .988 | 1.002 | .999 |
| Engine excerpt 1 | .896 | .891 | .994 |
| Periodic text | 1.029 | 1.021 | 1.020 |
| Distant blocks | .997 | .992 | 1.017 |
| Dictionary excerpt | 1.168 | .978 | .948 |
| Engine excerpt 2 | .896 | .888 | .980 |
| Engine excerpt 3 | .914 | .898 | 1.006 |
| Engine excerpt 4 | .876 | .863 | .980 |

Seven rotated CPU-local intervals. The four engine excerpts exercised
8,703–12,021 direct-distance calls per block. Random and periodic blocks
called it twice or never, respectively. The selected local branch cuts
20-bit primitive time to .388× in the first comparator, but that is not
the block-level result. No transfer, storage, or cache claim.

65,000 low-level states check return and final registers under arbitrary
range state, refills and truncation. Clean candidate adds 12 native
round trips, full and truncated state/output equality, and affected DF23
and DF29 regressions. Intact coded input and existing error categories unchanged.
