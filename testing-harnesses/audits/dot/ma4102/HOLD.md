# Superseded by MA4128: skip original import-only failed runner

The pre-compilation failure was an unused test import. It did not produce a
Go test receipt. [MA4128](../ma4128/RESULTS.md) already ran the corrected
experiment and preserved focused exact/race and paired memory-pressure
controls. Do not run this historical entry again during recovery.
