# MA3400: match the 16 MiB multipart checkpoint experiment on stock

MA3392 passed its ordinary production-floor trace. Perform the same
valid create/abort workload, retained part, deep and independent replay
checks on the unmodified audited owner. Only the expected checkpoint
position changes in the test. Verify the same published prefix remains
and no unexpected trigger fired; keep logical replay bytes separate
from open latency. Use actual stamped owner source bytes, ordinary
and race. This replaces an extrapolation from the 8 KiB pilot.

## Result
Stock ordinary made 9,252 valid multipart create/abort pairs,
wrote 17,041,155 journal bytes, and kept all 17,041,155 B as
the quiet replay suffix. Stock race repeated at 17,041,123 B.
The independently qualified MA3392 candidate left 239,526 B
ordinary and 261,549 B race at the same production threshold
and workload. Both versions preserved the retained part,
full/adopted replay and deep verification. This is a ~98.6%
suffix reduction for this workload, not a wall-time claim.
