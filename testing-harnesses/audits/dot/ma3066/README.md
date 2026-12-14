# MA3066 · Historical and vector prerequisites restored

All **11 of 11** fresh selections passed with the official Go 1.27.0
test runner on exact DF94 production source plus the MA3055 test-only
change. The subset is the ten MA3062 setup failures and the repaired
concurrent inventory test, which passed again on its first attempt.
No selections were reused or skipped.

Five genuine historical binaries were built from exact commit source
blobs and placed in the existing runner cache. All three restored
vector fixtures matched their pinned blobs. See the binary hashes,
fixture proof and scoped summary in `raw/`.

MA3062 remains the separate record of the 2,290-selection fast run:
1,987 passed, 293 skipped, and ten failed before prerequisites were
restored. This retest did not rerun the 2,290 selections, change
production code, or execute the full test suite.
