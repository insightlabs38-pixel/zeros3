# MA1893: Sparse representation roots favor a bounded reverse join

The final deep representation proof currently tries every distinct live
manifest path. The prototype walks up to one-quarter as many names (with
an absolute cap), intersects the existing live set, sorts, and validates
each selected root normally. Errors or a dense directory use stock.
Unlike MA32's earlier dormant-store hint, this tests the final deep proof
and a store with some attached roots.

| Fixture | Root open attempts (only this phase) | Whole Verify CPU | Whole Verify wall |
|---|---:|---:|---:|
| 1,536 ordinary objects | 1,536→0 | 41.08→35.60 ms | 25.59→24.23 ms |
| 1,536 ordinary + 8 TAR reps | 1,544→8 | 82.99→71.54 ms | 51.38→45.00 ms |
| 64 ordinary + 32 TAR reps | 96→96 | 116.01→118.12 ms | 63.29→63.35 ms |

Medians of three rotated pairs. 18 full reports and 48 signed ranges
matched. This is a frozen-tree result; a directory census can observe a
different boundary than per-key reopen when optional roots are published
or retired during a Verify. Keep the code as an experiment until that
contract is tested; do not use the census to skip actual root validation.
