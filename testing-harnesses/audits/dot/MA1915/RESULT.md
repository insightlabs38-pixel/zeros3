# MA1915: A smaller cold scratch pool helps only the small-object cohort

MA1907 plus a 64 KiB pool for bodies that fit, retaining the existing
large buffer for wider bodies. The full stage had identical fixed
generation files, catalog and run digests. Four rotated pairs per
shape; two forced GCs before each timed stage to test cold reuse.

| Stage | Allocated MB, stock→two pools | CPU ms | Wall ms |
|---|---:|---:|---:|
| Small | 2.67→1.69 | 16.98→16.69 | 19.31→19.46 |
| Wide | 2.97→2.97 | 37.56→37.67 | 40.54→40.43 |
| Mixed | 4.01→4.07 | 53.29→49.26 | 55.44→61.88 |

Additional scratch capacity is not free in mixed stages. Forced cold
allocation saving is real for small-only but no robust timing benefit
or warm-production gain established. Do not add a default pool.
