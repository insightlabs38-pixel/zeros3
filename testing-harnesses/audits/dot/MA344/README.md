# MA344: Allocate representation pointers only on the first positive closure

**Selected for lower transient allocation.** LR186's sparse positive hash table slowed even low nonzero densities. Use the scan's existing byte-per-ordinal metadata to track both the first manifest check and the first representation observation. Keep MA342's direct dense pointer table for positive closures, but allocate it only on the first positive result. An observed absence or fault stays seen when the publication flag later becomes true, and negative-only scans allocate no pointer table.

Raw fixed generated native packed marks, isolated relative to MA342 with no positive representation roots:

| Roots | Stock / candidate / stock-repeat allocated per mark | Stock / candidate / stock-repeat CPU time |
|---:|---:|---:|
| 4,096 | 3,942,160 / 3,909,448 / 3,940,144 B | 7.50 / 7.62 / 7.02 ms |
| 32,768 | 30,700,472 / 30,440,332 / 30,700,032 B | 61.21 / 58.80 / 61.08 ms |

Same live chunk sets and rotation vectors for every independent copy. No performance or peak RSS claim. A representation-capable workload with at least one positive will still allocate the dense table. Native positive, absent, fault-once and publication transition fixtures passed, as did targeted reference and DF48 cases, race and standalone vet/build. Requalified the composed MA343+MA344 engine independently.

Reproduce the production overlay from MA343 SHA-256 5cbf0d9792abcea7b37ac9f0982f2f48b6abf8fb9c62eece3302ee50ba8eacb3 with selected.patch. The isolated patch applies to MA342 and gives SHA-256 3672d7db1425f18c8abf5da5810bdf359348d96bd68cea8826ee5904fb04957a. Do not apply both. Apply native-fixtures.patch after the MA342 equivalent when running native tests. Use MA339 fixed-fixture instructions for 4,096 and the MA344-prefixed variables/functions in code/ma344_large_test.go for 32,768. Aggregate scripts check identical reuse vectors and report medians.
