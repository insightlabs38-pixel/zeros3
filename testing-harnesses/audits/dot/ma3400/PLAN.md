# MA3400: match the 16 MiB multipart checkpoint experiment on stock

MA3392 passed its ordinary production-floor trace. Perform the same
valid create/abort workload, retained part, deep and independent replay
checks on the unmodified audited owner. Only the expected checkpoint
position changes in the test. Verify the same published prefix remains
and no unexpected trigger fired; keep logical replay bytes separate
from open latency. Use actual stamped owner source bytes, ordinary
and race. This replaces an extrapolation from the 8 KiB pilot.
